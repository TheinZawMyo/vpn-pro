# VPN Platform လုပ်ငန်းသုံး VPS Setup လမ်းညွှန် (မြန်မာဘာသာ)

ဤ folder သည် VPS များဝယ်ယူပြီး WireGuard / Outline / Xray တို့ဖြင့် VPN ဝန်ဆောင်မှုရောင်းချမည့် လုပ်ငန်းအတွက်
လိုအပ်သော assessment နှင့် setup လမ်းညွှန်များ ဖြစ်သည်။

> အရေးကြီး — လက်ရှိ repository တွင် **control plane (Laravel for Go app)** သာ ရှိသည်။
> VPN node ပေါ်တွင် run ရမည့် **node agent binary/service ကို မရေးရသေးပါ**။
> WireGuard flow အပြည့်အစုံအလုပ်လုပ်ရန် node agent ကို ဖြည့်ရေးပြီး VPS တိုင်းတွင် deploy လုပ်ရမည်။

## စာရွက်စာတမ်းများ

| ဖိုင် | အကြောင်းအရာ |
| --- | --- |
| [production-readiness.md](production-readiness.md) | လက်ရှိ code က လုပ်ငန်းအတွက် ဘယ်လောက်အဆင်သင့်ဖြစ်ပြီး ဘာတွေလိုသေးလဲ၊ ဦးစားပေးလုပ်ရမည့်စာရင်း |
| [control-plane-setup.md](control-plane-setup.md) | Control plane VPS (PostgreSQL, app, queue worker, scheduler, HTTPS, backup) setup |
| [node-agent-protocol.md](node-agent-protocol.md) | Node agent နှင့် control plane ကြား signed API contract |
| [wireguard-node-setup.md](wireguard-node-setup.md) | WireGuard VPN node VPS setup နှင့် admin ထဲတွင် node မှတ်ပုံတင်နည်း |
| [outline-node-setup.md](outline-node-setup.md) | Outline VPS setup နှင့် လက်ရှိ manual provisioning/revocation လုပ်နည်း |
| [xray-node-setup.md](xray-node-setup.md) | Xray (VLESS + REALITY) VPS setup နှင့် platform ဘက်တွင် ထပ်လုပ်ရမည့်အရာများ |

## လက်ရှိ flow အတိုချုပ်

```text
Customer
  -> Plan ရွေး -> Payment တင် / Provider checkout
  -> Admin approve (manual) သို့မဟုတ် signed provider webhook
  -> Payment paid + Subscription active (entitlement snapshot)
  -> Customer က Protocol + Region + (WireGuard ဆိုလျှင် public key) ဖြင့် Profile တောင်း
  -> Backend က subscription/entitlement/slot/capacity/tunnel IP စစ်၍ reserved profile ဖန်တီး
       WireGuard: signed command -> node agent -> agent အတည်ပြုမှ active + config
       Outline  : လက်ရှိတွင် admin က Outline key ကို manual ထည့်ပြီး active လုပ်ရသည်
       Xray     : platform ဘက်တွင် မရှိသေးပါ
```

## လုပ်ငန်းမစမီ အနည်းဆုံးလိုအပ်ချက်များ

1. WireGuard node agent ကို ဖြည့်ရေး/deploy လုပ်ပြီး staging တွင် add/remove/revoke/reconcile စမ်းရန်။
2. Control plane တွင် queue worker နှင့် scheduler (`schedule:run` cron) အမြဲ run နေရန်။
3. Node agent port ကို control plane IP မှသာ ဝင်နိုင်အောင် firewall/private network ချိတ်ရန်၊ HTTPS/TLS သုံးရန်။
4. Heartbeat ရပ်သွားသော node ကို `offline` ပြောင်းသည့် scheduled job နှင့် alert ထည့်ရန်။
5. Backup/restore နှင့် secret management စနစ်ချရန်။
6. ရောင်းချမည့်နိုင်ငံ၏ ဥပဒေ၊ hosting provider ToS နှင့် payment provider စည်းမျဉ်းများကို စစ်ဆေးရန်။
