package scraper

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/Azure/go-ntlmssp"
	v8 "rogchap.com/v8go"
)

type Timetable struct {
	OurEventId  string    `json:"ourEventId,omitempty"`
	Color       string    `json:"color,omitempty"`
	MainColor   string    `json:"mainColor,omitempty"`
	Title       string    `json:"title,omitempty"`
	ModuleDesc  string    `json:"moduleDesc,omitempty"`
	Room        string    `json:"room,omitempty"`
	Lecturer    string    `json:"lecturer,omitempty"`
	Description string    `json:"description,omitempty"`
	EventType   string    `json:"eventType,omitempty"`
	Start       time.Time `json:"start,omitempty"`
	End         time.Time `json:"end,omitempty"`
	Building    string    `json:"building,omitempty"`
	SourceId    string    `json:"sourceid,omitempty"`
}

func cleanString(input string) string {
	// Replace all tabs, newlines, and carriage returns with a space
	replacer := strings.NewReplacer("\t", " ", "\n", " ", "\r", " ")
	cleaned := replacer.Replace(input)

	// Use regex to replace multiple spaces with a single space
	space := regexp.MustCompile(`\s+`)
	cleaned = space.ReplaceAllString(cleaned, " ")

	// Trim leading and trailing spaces
	cleaned = strings.TrimSpace(cleaned)

	return cleaned
}

func NtlmAuthentication(user, password string) (string, error) {
	url := "https://webapp.coventry.ac.uk/Timetable-main/Timetable/Current#view=agendaWeek"
	client := &http.Client{
		Transport: ntlmssp.Negotiator{
			RoundTripper: &http.Transport{},
		},
	}

	req, _ := http.NewRequest("GET", url, nil)
	req.SetBasicAuth(user, password)
	res, _ := client.Do(req)

	buf := new(bytes.Buffer)
	_, err := buf.ReadFrom(res.Body)
	if err != nil {
		return "", err
	}

	return buf.String(), nil
}

func getTimetableJsObject(username, password string) (string, error) {
	s, err := NtlmAuthentication(username, password)
	if err != nil {
		fmt.Println(err)
		return "", err
	}

	formatedS := cleanString(s)
	match, err := regexp.Compile("events: \\[(.*?)\\]")
	foundStr := match.FindString(formatedS)
	replacer := strings.NewReplacer("//Event Details", " ", "//Border and Head", " ")
	cleanedS := replacer.Replace(foundStr)

	if err != nil {
		fmt.Println(err)
		return "", err
	}
	final := cleanedS[8:]

	return final, err
}

func convertJsObjectToJsonString(obj string) (string, error) {
	ctx := v8.NewContext()
	_, err := ctx.RunScript(`const events = `+obj, "math.js")
	if err != nil {
		return "", err
	}

	_, err = ctx.RunScript("const result = events", "main.js")
	if err != nil {
		return "", err
	}

	val, _ := ctx.RunScript("JSON.stringify(result)", "value.js")
	return val.String(), nil
}

func GetTimetableArray(username, password string) ([]Timetable, error) {
	final, err := getTimetableJsObject(username, password)
	if err != nil {
		fmt.Println(err.Error())
		return nil, nil
	}

	jsonObj, err := convertJsObjectToJsonString(final)
	if err != nil {
		fmt.Println(err.Error())
		return nil, nil
	}

	arr := []Timetable{}
	err = json.Unmarshal([]byte(jsonObj), &arr)
	if err != nil {
		fmt.Println(err.Error())
		return nil, nil
	}

	return arr, nil
}
