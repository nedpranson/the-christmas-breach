package level

const story1 = `--- Level 1: The Cookie Jar ---

December 1st, 02:14 AM.

Santa Claus has gone fully automated. Gone are the days of manual wooden toy assembly; the North Pole now operates on Kubernetes clusters, automated supply chains, zero-trust cloud infrastructure, and AI-driven naughty/nice algorithms.

But two hours ago, everything went silent.

A mysterious threat actor successfully compromised the North Pole Internal Network. They’ve locked the Master Delivery Schedule, wiped the elf directory, hijacked Santa's automated sleigh, and left behind a ransom note demanding 500,000 Bitcoin or Christmas is canceled permanently.

With the Head Elf of Cybersecurity currently locking himself in a supply closet and panicking in a pile of tinsel, emergency protocol "S.O.S. (Save Our Sleigh)" has been activated. You are the North Pole's absolute last line of defense.

Right after the main system dropped into emergency triage mode, the attackers thought they locked every elf out. Turns out, their sloppy deployment script left a test session token sitting wide open right on the main homepage with zero passwords required. None of the elves know where browser storage lives, so maybe you could take a peek inside that client-side jar of crumbs for them.`

const story2 = `--- Level 2: The Reindeer Gatekeeper ---

December 3rd, 09:47 AM.

While two sysadmin elves in the corner argue over whether a candy cane counts as a hardware security token, you trace the breach toward the workshop's internal routing portal.

A digital bouncer slams the door in your face with a blunt 403 Forbidden. Fortunately, whoever configured it must have been half-asleep in a snowbank, because the server's error response practically shouts a hint about what secret password-header it's looking for. Hopefully you can help these baffled elves figure out what paperwork the bouncer wants to see.`

const story3 = `--- Level 3: Reindeer Protocol Probe ---

December 6th, 04:22 PM.

Out on the runway, Rudolph's smart-collar is blinking HTTP status codes in Morse and a sleigh-tug drone just parked itself sideways in a snowdrift. You pivot to the main sleigh telemetry system, which coldly rejects standard web traffic with a 400 Bad Request.

The attackers patched the visible user interface, but an over-caffeinated elf left backend API responses and hidden code comments lying around that leak clues about their custom protocol. Perhaps you could gently poke the machinery and see what falls out for the sleigh crew.`

const story4 = `--- Level 4: The White-Space Blizzard ---

December 9th, 08:05 AM.

The breakroom dot-matrix printer has been screeching nonstop for twenty minutes, spitting out reams of suspiciously terrible elf poetry about sugarplums and tax compliance. Even the North Pole Poet Laureate swears he didn't write it.

Intercepted logs confirm the intruders communicated through this innocent-looking text file. The line breaks and spaces between words look absurdly uneven because someone packed a secret conversation right into the blank air -- and the poor Poet Laureate could really use a hand reading between the invisible lines.`

const story5 = `--- Level 5: Exif-Mas Photo Inspection ---

December 12th, 01:41 PM.

Someone replaced the wallpaper on Santa's main terminal screen with workshop_remodel.jpg -- a strangely cheerful picture of a grey cubicle and a broken espresso machine. Santa is taking it surprisingly personally, mostly because they rearranged his desktop icons.

The attackers left an innocent picture behind, forgetting that digital polaroids always keep a diary written on the back of the film. Santa already tried squinting at his monitor upside down, so maybe you can help him see what is tucked away in the metadata.`

const story6 = `--- Level 6: Packet Snowstorm ---

December 15th, 11:18 PM.

The IDS siren finally goes off, though it takes five minutes to realize it wasn't just a wrapping-paper robot accidentally DDoSing the breakroom microwave again. The North Pole's automated network capture caught live traffic right as data exfiltration began.

Millions of packets flew across the wire, and in classic rush-job fashion, the attackers transferred stolen files out in the open without locking down the stream. The NOC elves are already lost in the snowdrifts, hoping someone can help follow those footprints through the PCAP blizzard.`

const story7 = `--- Level 7: The Grinch's Multi-Layer Cipher ---

December 18th, 06:09 PM.

A weather-balloon antenna on the roof -- currently thawed out with a hairdryer and three mugs of hot cocoa -- picked up intercepted radio signals broadcasting a string of pure nonsense from the syndicate.

They boasted online about their "unbreakable custom cryptography," which turns out to be nothing more than ancient classical ciphers wrapped inside multiple layers of encoding like a Russian nesting doll. Could you help these baffled elves peel back the wrappers and see what is actually inside?`

const story8 = `--- Level 8: Bad RSA Secret Santa ---

December 20th, 03:53 PM.

Emergency recovery comms are locked behind RSA encryption, and the Head Elf has finally emerged from the supply closet wearing a garland like a tactical bandolier to confess: the keys were generated under a strict "pick two primes you can remember after three eggnogs" policy from an outdated 1998 toy catalogue.

The math is frail, the entropy is tragic, and with a bit of factoring help from you, the workshop might finally get that lock open.`

const story9 = `--- Level 9: Elf-ware.exe - The Trojan Workshop ---

December 22nd, 09:16 PM.

Half the assembly line downloaded optimize_toys.exe because the popup promised "400% faster glitter application and zero tinsel tangles." Now the conveyor belts are aggressively blasting polka music while a rogue binary phones home from every elf workstation.

It's a trap, obviously, though the assembly-line elves are mostly just trying to make the polka stop. Maybe you could take a look inside the compiled code and see what secrets it has been hoarding in memory.`

const story10 = `--- Level 10: Ransomware Rescue - The Final Kill-Switch ---

December 24th, 11:42 PM.

Eighteen minutes to midnight. Out on the tarmac, Santa's automated sleigh is hovering three feet off the snow making dial-up modem noises while eight very confused reindeer wait in hi-vis safety vests.

This is it: the master ransomware binary holding the sleigh and the Master Delivery Schedule hostage. The attackers packed the executable tight and threw in anti-debugging tricks to keep everyone guessing. Every elf on the runway is crossing their mittens -- if anyone can unpack this digital beast, slip past its evasion checks, and reach the emergency kill-switch in time for Christmas, it's you.`

var stories = [11]string{
	"",
	story1, story2, story3, story4, story5,
	story6, story7, story8, story9, story10,
}
