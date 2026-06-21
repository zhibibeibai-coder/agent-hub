锘?--
tags: [reference, cubesandbox, vm, deployment]
created: 2026-06-05
updated: 2026-06-05
---

# CubeSandbox VM 鏉╃偞甯撮幐鍥у础

> 缂佹瑥鍙炬禒?Agent / 閺傞绱扮拠婵堟暏閻ㄥ嫬鎻╅柅鐔稿复閸忋儲澧滈崘灞烩偓?
## VM 娣団剝浼?
| 妞ゅ湱娲?| 閸?|
|------|-----|
| IP | `192.168.104.129` |
| 閻劍鍩涢崥?| `lumo` |
| 鐎靛棛鐖?| `laijunze123` |
| SSH | `ssh lumo@192.168.104.129` |
| Kernel | `6.6.69-cube.pvm.host.005.x` (PVM) |
| OS | Ubuntu 24.04 LTS |

## CubeSandbox API

| 妞ゅ湱娲?| 閸?|
|------|-----|
| API Endpoint | `http://192.168.104.129:3000` |
| API Key | `dummy` |
| Template ID | `tpl-2e952e0e8f7d4668bf6961fe` |
| Health Check | `curl http://192.168.104.129:3000/health` |
| 闂€婊冨剼 | `ccr.ccs.tencentyun.com/ags-image/sandbox-code:latest` |

## 韫囶偊鈧喕绻涢幒銉礄SSH Key 瀹告煡鍘ょ純顕嗙礆

Windows 娑撶粯婧€閸?VM 瀹告煡鍘ゆ總?SSH Key 閸忓秴鐦戦惂璇茬秿閿涘瞼娲块幒銉窗

```bash
ssh lumo@192.168.104.129
```

## agent-hub 閻滎垰顣ㄩ崣姗€鍣?
閸?Windows PowerShell 闁插矁绐?agent-hub 閸撳稄绱濈拋鍓х枂鏉╂瑤绨洪敍?
```powershell
# CubeSandbox
$env:CUBE_API_URL = "http://192.168.104.129:3000"
$env:CUBE_API_KEY = "dummy"
$env:CUBE_TEMPLATE_ID = "tpl-2e952e0e8f7d4668bf6961fe"

# LLM API Keys
$env:MIMO_API_KEY = "<set in .env or shell>"
$env:DEEPSEEK_API_KEY = "<set in .env or shell>"
$env:CLAUDE_API_KEY = "<set in .env or shell>"
$env:GPT_API_KEY = "<set in .env or shell>"

# Go
$env:PATH = "E:\go\bin;$env:PATH"
$env:GOPROXY = "https://goproxy.cn,direct"
```

## 妤犲矁鐦夐柧鎹愮熅

```powershell
cd "E:\claude skill\agent-hub"
go build -o agent-hub.exe ./cmd/hub/
.\agent-hub.exe "娴ｇ姷娈戦惍鏃傗敀閻╊喗鐖?
```

閸氼垰濮╅弮璺虹安鐠囥儳婀呴崚甯窗
```
Workers: 3 (sandbox, harness=coder/review/test/research) | Pool: 0/6 [least_in_flight]
```

## VM 閺堝秴濮熺粻锛勬倞

```bash
# 閺屻儳婀呴幍鈧張?CubeSandbox 閺堝秴濮熼悩鑸碘偓?sudo systemctl list-units 'cube-sandbox*' --no-pager

# 闁插秴鎯庨崡鏇氶嚋閺堝秴濮?sudo systemctl restart cube-sandbox-cube-api

# 閺屻儳婀呴弮銉ョ箶
sudo journalctl -u cube-sandbox-cube-api -f

# 閺屻儳婀呭Ο鈩冩緲
cubemastercli tpl list

# 閺屻儳婀呴崑銉ユ倣閻樿埖鈧?curl http://localhost:3000/health
```

## KVM 濞夈劍鍓版禍瀣€?
PVM kernel 閸氼垰濮╅弮鍫曟付鐟曚礁濮炴潪?`kvm-pvm` 濡€虫健閹靛秷鍏樻担璺ㄦ暏 `/dev/kvm`閿?
```bash
# 濡偓閺?KVM
ls -la /dev/kvm

# 婵″倹鐏夊▽鈩冩箒閿涘本澧滈崝銊ュ鏉?sudo modprobe kvm-pvm

# 瀵偓閺堥缚鍤滈崝銊ュ鏉炴枻绱欏鏌ュ帳缂冾噯绱?cat /etc/modules-load.d/kvm-pvm.conf
# 鏉堟挸鍤? kvm-pvm
```

## 缂冩垹绮堕幏鎾村ⅳ

```
Windows Host (192.168.104.1)
    閳?    閳?SSH (Key auth, port 22)
    閳?    閳?Ubuntu VM (192.168.104.129)
    閳规壕鏀?CubeAPI (:3000)
    閳规壕鏀?CubeMaster (:8089)
    閳规壕鏀?CubeProxy
    閳规壕鏀?Cubelet
    閳规壕鏀?MySQL, Redis, CoreDNS
    閳规柡鏀?Network Agent (:19090)
```

## 閺佸懘娈伴幒鎺撶叀

| 闂傤噣顣?| 鐟欙絽鍠?|
|------|------|
| SSH 鏉╃偘绗夋稉?| 濡偓閺?VM 閺勵垰鎯佹潻鎰攽閿涙瓪vmrun list`閿涙稒顥呴弻?IP閿涙瓪vmrun getGuestIPAddress` |
| CubeAPI 閺冪姴鎼锋惔?| SSH 鏉?VM閿涙瓪sudo systemctl restart cube-sandbox-cube-api` |
| KVM 缂傚搫銇?| `sudo modprobe kvm-pvm` |
| Sandbox 閸掓稑缂撴径杈Е (500) | 鐠у嫭绨稉宥堝喕閿涘瞼鐡戦崙鐘殿潡闁插秷鐦敍娑欏灗濡偓閺?`sudo journalctl -u cube-sandbox-cubemaster` |
| Pipeline 鐡掑懏妞?| 濡偓閺?LLM API key 閺勵垰鎯侀張澶嬫櫏閿涙稒顥呴弻銉х秹缂佹粏绻涢柅姘偓?|
