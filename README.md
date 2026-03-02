**FOR EDUCATION ONLY**

**This tool is strictly for learning purposes on systems YOU OWN or have explicit permission to test. Any other use is illegal and not condoned.**

# killaweb 🩸💀

A **super simple, educational DDoS simulation tool** written in pure Golang that you can run right in your terminal.

**Just for learning & messing around on your OWN localhost or test environment only.**

## How it looks when you run it

```bash
Enter URL:
http://localhost:3000/
Enter number of workers:
100
Starting DDoS attack on http://localhost:3000/ with 100 workers...
```

boom boom pow pow (only on your own machine tho)

## ⚠️⚠️⚠️ MEGA IMPORTANT WARNING ⚠️⚠️⚠️

**This tool is made PURELY for EDUCATIONAL PURPOSES and to understand how HTTP flood / basic volumetric attacks work.**

❌ **DO NOT USE THIS TOOL against any website, server, API that YOU DO NOT OWN or DO NOT HAVE EXPLICIT WRITTEN PERMISSION to stress-test.**

❌ Using it to attack real websites, even "just for fun" or "to take revenge", is **ILLEGAL** in almost every country (Vietnam included – Điều 285, 289 Bộ luật Hình sự 2015 sửa đổi).

❌ If you get caught → **police** + **fine** + **jail** + internet forever sadge :(

**You have been warned 9000 times 🔴**

## Features (aka what it actually does)

- Asks for target URL
- Asks how many concurrent workers (goroutines) you want
- Spams HTTP GET requests as fast as your poor laptop allows
- Shows requests per second (very roughly)
- Can be killed gracefully with Ctrl+C (most of the time :v)

## Why I made this?

To help people understand:

- How ridiculously easy it is to generate a lot of traffic
- Why real websites need Cloudflare / Akamai / WAF / rate limiting / CDN
- That "DDoS for hire" services are basically selling the same thing… just with more bots and stolen credit cards

But again: **this is practice code only**. Don't be the script-kiddie stereotype ok? 🐧💀

## Run it yourself

```bash
git clone https://github.com/yourname/killaweb.git
cd killaweb
go run main.go
# or
go build -o killaweb && ./killaweb
```

Have fun learning… and please don't do crime 💔
