# Serif Take Home Challenge

*DATE*: Friday 2026-06-12
*Candidate*: Kevin Mulholland
*Position*: Full Stack - Go & Vue JS

---

## Resources

- [Take Home Challenge](https://github.com/serif-health/takehome/blob/main/FS_README.md)

## How to Run

### Backend

navigate to *backend* run in cli `go run ./cmd/*`

### Frontend

In separate cli tab
navigate to frontend
Install the packages `npm install`
Then run `npm run dev`

## Things I would like to improve upon

- Search
  - Add a fuzzy search
  - include the optional provider identifiers

- In Network
  - Include the provider_references within the results

- UI
  - Back button / home button

- Testing
  - Go testing with Testify
  - Front-end testing with Vitest

## Thoughts

This was a fantastic experience — I spent roughly 7 hours on the project, most of it on the API.
Coming from 5 years as a frontend engineer (with an earlier full-stack background in Laravel and Vue),
I was familiar with the concepts but new to implementing them in Go. I'm happy with how it came
together, particularly the streaming JSON parser and cache layer, and I see clear room to improve
performance further.

I gave the frontend a bit of polish using PrimeVue. I hope you enjoy it!
