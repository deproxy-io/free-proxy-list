<a href="https://deproxy.io">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="assets/banner-dark.svg">
    <img src="assets/banner-light.svg" alt="DeProxy free proxy list" width="100%">
  </picture>
</a>

# Free proxy list, tested twice over HTTPS

Free HTTP, SOCKS4 and SOCKS5 proxies. Each one loaded a real HTTPS page twice before it was listed. No signup and no API key.

[Download](#download) · [Use it](#use-it) · [How we test](#how-we-test) · [Stay safe](#stay-safe) · [Contribute](.github/CONTRIBUTING.md)

## Download

<!-- stats:start -->
**235 working proxies** out of 8,832 tested. Last check: 28 December 2026, 17:31 UTC.

| List | Proxies | Download |
|:---|---:|:---|
| **All** | **235** | [TXT](proxies/all.txt) · [JSON](proxies/all.json) · [CSV](proxies/all.csv) |
| HTTP | 70 | [TXT](proxies/http.txt) |
| SOCKS4 | 102 | [TXT](proxies/socks4.txt) |
| SOCKS5 | 63 | [TXT](proxies/socks5.txt) |

### By country

[Indonesia](proxies/countries/ID.txt) 43 · [Bangladesh](proxies/countries/BD.txt) 13 · [United States](proxies/countries/US.txt) 11 · [Brazil](proxies/countries/BR.txt) 9 · [India](proxies/countries/IN.txt) 9 · [Cambodia](proxies/countries/KH.txt) 8 · [Colombia](proxies/countries/CO.txt) 7 · [Russia](proxies/countries/RU.txt) 7 · [Vietnam](proxies/countries/VN.txt) 7 · [Argentina](proxies/countries/AR.txt) 6 · [Mexico](proxies/countries/MX.txt) 6 · [Philippines](proxies/countries/PH.txt) 6 · [Netherlands](proxies/countries/NL.txt) 5 · [Pakistan](proxies/countries/PK.txt) 5 · [Thailand](proxies/countries/TH.txt) 5 · [Chile](proxies/countries/CL.txt) 4 · [Ecuador](proxies/countries/EC.txt) 4 · [Hong Kong](proxies/countries/HK.txt) 4 · [Nepal](proxies/countries/NP.txt) 4 · [Poland](proxies/countries/PL.txt) 4 · [Türkiye](proxies/countries/TR.txt) 4 · [Albania](proxies/countries/AL.txt) 3 · [Bulgaria](proxies/countries/BG.txt) 3 · [Germany](proxies/countries/DE.txt) 3 · [Iran](proxies/countries/IR.txt) 3 · [Romania](proxies/countries/RO.txt) 3 · [South Korea](proxies/countries/KR.txt) 3 · [Ukraine](proxies/countries/UA.txt) 3 · [Venezuela](proxies/countries/VE.txt) 3 · [Botswana](proxies/countries/BW.txt) 2 · [Canada](proxies/countries/CA.txt) 2 · [Iraq](proxies/countries/IQ.txt) 2 · [Japan](proxies/countries/JP.txt) 2 · [Kyrgyzstan](proxies/countries/KG.txt) 2 · [Libya](proxies/countries/LY.txt) 2 · [Peru](proxies/countries/PE.txt) 2 · [Singapore](proxies/countries/SG.txt) 2 · [Syria](proxies/countries/SY.txt) 2 · [Australia](proxies/countries/AU.txt) 1 · [Bolivia](proxies/countries/BO.txt) 1 · [Bosnia & Herzegovina](proxies/countries/BA.txt) 1 · [China](proxies/countries/CN.txt) 1 · [Congo](proxies/countries/CG.txt) 1 · [Czechia](proxies/countries/CZ.txt) 1 · [Dominican Republic](proxies/countries/DO.txt) 1 · [France](proxies/countries/FR.txt) 1 · [Honduras](proxies/countries/HN.txt) 1 · [Israel](proxies/countries/IL.txt) 1 · [Kenya](proxies/countries/KE.txt) 1 · [Lesotho](proxies/countries/LS.txt) 1 · [Moldova](proxies/countries/MD.txt) 1 · [Niger](proxies/countries/NE.txt) 1 · [Nigeria](proxies/countries/NG.txt) 1 · [Panama](proxies/countries/PA.txt) 1 · [Paraguay](proxies/countries/PY.txt) 1 · [South Africa](proxies/countries/ZA.txt) 1 · [Spain](proxies/countries/ES.txt) 1 · [Sweden](proxies/countries/SE.txt) 1 · [Zimbabwe](proxies/countries/ZW.txt) 1
<!-- stats:end -->

## Use it

**curl**

```bash
# Every working proxy, fastest first
curl -sL https://raw.githubusercontent.com/deproxy-io/free-proxy-list/main/proxies/all.txt

# Send a request through the fastest one
curl -m 15 -x "$(curl -sL https://raw.githubusercontent.com/deproxy-io/free-proxy-list/main/proxies/all.txt | head -1)" https://api.ipify.org
```

**Python**

```python
import requests

url = "https://raw.githubusercontent.com/deproxy-io/free-proxy-list/main/proxies/http.txt"

for address in requests.get(url, timeout=30).text.split():
    proxy = f"http://{address}"
    try:
        r = requests.get("https://api.ipify.org", proxies={"https": proxy}, timeout=15)
        r.raise_for_status()
    except requests.RequestException:
        continue  # free proxies fail often, so try the next one
    print(proxy, "works, exit IP", r.text)
    break
```

**File formats**

| File | Each entry |
|:---|:---|
| `all.txt`, `countries/*.txt` | `protocol://ip:port` |
| `http.txt`, `socks4.txt`, `socks5.txt` | `ip:port` |
| `all.json`, `all.csv` | `protocol`, `ip`, `port`, `country`, `exit_ip`, `latency_ms` |

All files are sorted fastest first. `country` is where your traffic comes out, and `latency_ms` is the slower of the two tests.

## How we test

1. **Collect** proxies from the public lists under [Sources](#sources) and remove duplicates.
2. **Test** each one by loading an HTTPS page through it. The page's certificate is verified, so a proxy that intercepts the encrypted connection fails.
3. **Test again.** Only proxies that pass both times are listed.
4. **Publish** the result here. An update is scheduled every 2 hours.

Free proxies go offline without notice, and some will have stopped by the time you download the list. Set a short timeout and move on to the next one.

To run the test yourself, install [Go](https://go.dev/dl/) 1.24 or newer:

```bash
git clone https://github.com/deproxy-io/free-proxy-list
cd free-proxy-list/checker
go run . -limit 2000
```

## Stay safe

You don't know who runs a public proxy. The owner can see which sites you connect to, and can read or change anything sent over plain HTTP.

- Never use one for logins, payments or private data.
- Never turn off certificate checks to make one work.

Free proxies suit learning, testing and small jobs where a failure doesn't matter. For work that needs a stable connection, DeProxy sells [residential, mobile, ISP and datacenter proxies](https://deproxy.io/pricing).

## Sources

[iplocate/free-proxy-list](https://github.com/iplocate/free-proxy-list) · [monosans/proxy-list](https://github.com/monosans/proxy-list) · [proxyscrape/free-proxy-list](https://github.com/proxyscrape/free-proxy-list)

Thank you to their maintainers. If your IP address is listed here and shouldn't be, [open an issue](https://github.com/deproxy-io/free-proxy-list/issues) and we'll remove it.

## Licence

[MIT](LICENSE). The list is provided as is, without any warranty.
