package greetings

import (
	"errors"
	"fmt"
	"math/rand"

	
)

// Hello returns a greeting for the named person.
func Hello(name string) (string, error) {
    // If no name was given, return an error with a message.
    if name == "" {
        return name, errors.New("empty name")
    }
    // Create a message using a random format.
    message := fmt.Sprintf(randomFormat(), name)
    return message, nil
}

//map syntax = make(map[key-type]value-type)

func Hellos(names []string) (map[string]string, error){
    // A map to associate names with messages.
    //Create a messages map to associate each of the received names (as a key) with a generated message (as a value).
    messages := make(map[string]string)

    for _,name := range names {
        message,err := Hello(name)
        if(err != nil){
            return nil, err
        }
        messages[name] = message

    }
    return messages, nil
}

func randomFormat() string {
    formats := []string{
        "Hi, %v. Welcome!",
        "Great to see you, %v!",
        "Hail, %v! Well met!",
    }

    return formats[rand.Intn(len(formats))]
}

//functions starting from small letters indicate can be used only within the package like randomFormat
// randomFormat returns a random greeting format. with the range of our length of slice