package main

import (
	"bufio"
	"context"
	"fmt"
	"log"
	"os"
	"path"
	"strconv"
	"strings"
	"time"

	"github.com/skip2/go-qrcode"
	"github.com/spf13/pflag"
)

const version = "v1.4.0"

func main() {
	if err := run(context.Background()); err != nil {
		log.Fatal(err)
	}
}

func promptCredentials() (string, string, error) {
	reader := bufio.NewReader(os.Stdin)

	fmt.Print("Email: ")
	email, err := reader.ReadString('\n')
	if err != nil {
		return "", "", err
	}

	fmt.Print("Password: ")
	password, err := reader.ReadString('\n')
	if err != nil {
		return "", "", err
	}

	return strings.TrimSpace(email), strings.TrimSpace(password), nil
}

func run(ctx context.Context) error {
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "register":
			email, password, err := promptCredentials()
			if err != nil {
				return err
			}
			if err := registerUser(email, password); err != nil {
				return err
			}
			fmt.Println("Account created! Run `zaps login` to authenticate your CLI.")
			return nil

		case "login":
			email, password, err := promptCredentials()
			if err != nil {
				return err
			}
			if _, err := loginAndFetchAPIKey(email, password); err != nil {
				return err
			}
			fmt.Println("Logged in! API key saved to ~/.zaps.json")
			return nil

		case "config":
			fs := pflag.NewFlagSet("config", pflag.ExitOnError)
			apiKey := fs.String("apikey", "", "Set your ZAPS API key")
			_ = fs.Parse(os.Args[2:])
			if *apiKey == "" {
				return fmt.Errorf("usage: zaps config --apikey <your-api-key>")
			}
			if err := SaveAPIKey(*apiKey); err != nil {
				return err
			}
			fmt.Println("API key saved to ~/.zaps.json")
			return nil
		}
	}

	fmt.Printf("Welcome To ZAPS. This version is %s\n", version)

	slug := pflag.StringP("slug", "s", "", "Custom slug for your shorten link")
	expire := pflag.StringP("expire", "e", "", "Expiration duration (e.g. 1h, 24h, 7d)")
	qr := pflag.BoolP("qr", "q", false, "Generate a QR Code for the shorten link")
	saveQR := pflag.BoolP("save", "S", false, "Save the QR Code to a file")
	pflag.Parse()

	originalLink := pflag.Arg(0)
	if originalLink == "" {
		return fmt.Errorf("usage: zaps <url> [-s slug] [-e 1h|7d] [-q] [-S] | zaps <login|register|config>")
	}

	var expirationTime *time.Time
	if *expire != "" {
		dur, err := parseExpireDuration(*expire)
		if err != nil {
			return err
		}
		t := time.Now().Add(dur)
		expirationTime = &t
	}

	shURL, err := sendLinkToCreateLink(originalLink, *slug, expirationTime)
	if err != nil {
		return err
	}
	fmt.Printf("This is your shorten link: %s\n", shURL)

	if *qr || *saveQR {
		qrc, err := qrcode.New(shURL, qrcode.Medium)
		if err != nil {
			return err
		}

		if *qr {
			fmt.Println("This is your QR Code:")
			fmt.Println(qrc.ToSmallString(true))
		}

		if *saveQR {
			fileName := path.Base(shURL) + ".png"
			if err := qrc.WriteFile(256, fileName); err != nil {
				return err
			}
			fmt.Printf("The QR Code has been saved as %s\n", fileName)
		}
	}
	return nil
}

func parseExpireDuration(val string) (time.Duration, error) {
	if strings.HasSuffix(val, "d") {
		days, err := strconv.Atoi(strings.TrimSuffix(val, "d"))
		if err != nil || days <= 0 {
			return 0, fmt.Errorf("invalid expiration duration: %s", val)
		}
		return time.Duration(days) * 24 * time.Hour, nil
	}
	dur, err := time.ParseDuration(val)
	if err != nil || dur <= 0 {
		return 0, fmt.Errorf("invalid expiration duration: %s (e.g. 1h, 24h, 7d)", val)
	}
	return dur, nil
}
