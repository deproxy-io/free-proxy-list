# Free proxy list, tested over HTTPS

Free HTTP, SOCKS4 and SOCKS5 proxies, collected from public lists and tested before they are published. Run by [DeProxy](https://deproxy.io).

<!-- stats:start -->
**85 working proxies** out of 11924 tested. Last check: 28 December 2026, 16:01 UTC.

| List | Proxies | File |
|---|---:|---|
| All | 85 | [txt](proxies/all.txt) · [json](proxies/all.json) · [csv](proxies/all.csv) |
| HTTP | 18 | [txt](proxies/http.txt) |
| SOCKS4 | 39 | [txt](proxies/socks4.txt) |
| SOCKS5 | 28 | [txt](proxies/socks5.txt) |

<details>
<summary>By country (42)</summary>

| Country | Proxies |
|---|---:|
| [ID](proxies/countries/ID.txt) | 7 |
| [IN](proxies/countries/IN.txt) | 6 |
| [BR](proxies/countries/BR.txt) | 5 |
| [JP](proxies/countries/JP.txt) | 5 |
| [BD](proxies/countries/BD.txt) | 4 |
| [PK](proxies/countries/PK.txt) | 3 |
| [RU](proxies/countries/RU.txt) | 3 |
| [US](proxies/countries/US.txt) | 3 |
| [AR](proxies/countries/AR.txt) | 2 |
| [CM](proxies/countries/CM.txt) | 2 |
| [CO](proxies/countries/CO.txt) | 2 |
| [DE](proxies/countries/DE.txt) | 2 |
| [GB](proxies/countries/GB.txt) | 2 |
| [HK](proxies/countries/HK.txt) | 2 |
| [HU](proxies/countries/HU.txt) | 2 |
| [IR](proxies/countries/IR.txt) | 2 |
| [MY](proxies/countries/MY.txt) | 2 |
| [NL](proxies/countries/NL.txt) | 2 |
| [NP](proxies/countries/NP.txt) | 2 |
| [SG](proxies/countries/SG.txt) | 2 |
| [TH](proxies/countries/TH.txt) | 2 |
| [VN](proxies/countries/VN.txt) | 2 |
| [BG](proxies/countries/BG.txt) | 1 |
| [BO](proxies/countries/BO.txt) | 1 |
| [CA](proxies/countries/CA.txt) | 1 |
| [CH](proxies/countries/CH.txt) | 1 |
| [CL](proxies/countries/CL.txt) | 1 |
| [GF](proxies/countries/GF.txt) | 1 |
| [IQ](proxies/countries/IQ.txt) | 1 |
| [KE](proxies/countries/KE.txt) | 1 |
| [KG](proxies/countries/KG.txt) | 1 |
| [KR](proxies/countries/KR.txt) | 1 |
| [MG](proxies/countries/MG.txt) | 1 |
| [MX](proxies/countries/MX.txt) | 1 |
| [PE](proxies/countries/PE.txt) | 1 |
| [PH](proxies/countries/PH.txt) | 1 |
| [RO](proxies/countries/RO.txt) | 1 |
| [SE](proxies/countries/SE.txt) | 1 |
| [TW](proxies/countries/TW.txt) | 1 |
| [UA](proxies/countries/UA.txt) | 1 |
| [VE](proxies/countries/VE.txt) | 1 |
| [ZA](proxies/countries/ZA.txt) | 1 |

</details>
<!-- stats:end -->

## What "working" means here

Each proxy has to load a real HTTPS page twice in the same run. The TLS certificate is verified both times, so a proxy that intercepts our encrypted test is left out. The country is the one the test page saw, which is where your traffic comes out.

Free proxies go offline without notice. Some will have stopped working by the time you download the file, so test them again before you use them.

## Use it

```bash
# Every working proxy, fastest first
curl -sL https://raw.githubusercontent.com/deproxy-io/free-proxy-list/main/proxies/all.txt

# Try the fastest one
curl -x "$(curl -sL https://raw.githubusercontent.com/deproxy-io/free-proxy-list/main/proxies/all.txt | head -1)" https://api.ipify.org
```

```python
import requests

base = "https://raw.githubusercontent.com/deproxy-io/free-proxy-list/main/proxies"
data = requests.get(f"{base}/all.json", timeout=30).json()
fast = [p for p in data["proxies"] if p["protocol"] == "http" and p["latency_ms"] < 2000]
print(len(fast), "HTTP proxies answered in under 2 seconds")
```

`all.txt` and the country files hold `protocol://ip:port`. The protocol files hold `ip:port`. The JSON and CSV files add the country, exit IP and latency in milliseconds, which is the slower of the two tests.

## Before you use a free proxy

You don't know who runs a public proxy. The owner can see which sites you connect to, and can read or change anything sent over plain HTTP. Never use one for logins, payments or private data, and never turn off certificate checks to make one work.

They suit learning, testing and small jobs where a failure doesn't matter. For work that needs a stable connection, DeProxy sells [residential, mobile, ISP and datacenter proxies](https://deproxy.io/pricing).

## Run the checker yourself

You need [Go](https://go.dev/dl/) 1.24 or newer.

```bash
go run . -limit 2000
```

## Sources

Candidates come from [iplocate/free-proxy-list](https://github.com/iplocate/free-proxy-list), [monosans/proxy-list](https://github.com/monosans/proxy-list) and [proxyscrape/free-proxy-list](https://github.com/proxyscrape/free-proxy-list). Thank you to their maintainers.

If your IP address is listed here and shouldn't be, [open an issue](https://github.com/deproxy-io/free-proxy-list/issues) and we'll remove it.

## Licence

[MIT](LICENSE). The list is provided as is, without any warranty.
