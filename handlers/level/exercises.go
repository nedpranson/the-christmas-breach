package level

const story1 = `--- Level 1: The Cookie Jar ---

December 1st, 02:14 AM.

Santa Claus has gone fully automated. Gone are the days of manual wooden toy assembly; the North Pole now operates on Kubernetes clusters, automated supply chains, zero-trust cloud infrastructure, and AI-driven naughty/nice algorithms.

But two hours ago, everything went silent.

A mysterious threat actor successfully compromised the North Pole Internal Network. They've locked the Master Delivery Schedule, wiped the elf directory, hijacked Santa's automated sleigh, and left behind a ransom note demanding 500,000 Bitcoin or Christmas is canceled permanently.

With the Head Elf of Cybersecurity currently locking himself in a supply closet and panicking in a pile of tinsel, emergency protocol "S.O.S. (Save Our Sleigh)" has been activated. You are the North Pole's absolute last line of defense.

Right here on the main factory floor, the system has dropped into emergency triage mode. The attackers thought they locked every elf out, yet their sloppy deployment script left a test session token sitting wide open on the homepage with zero passwords required. None of the factory elves know where browser storage lives, so take a peek inside that client-side jar of crumbs for them.`

const hint1 = `inspect the browser's stored site data for the test session cookie left on the homepage.`

const story2 = `--- Level 2: The Reindeer Gatekeeper ---

December 3rd, 09:47 AM.

Stepping out through the heavy factory doors into the freezing courtyard, you find two sysadmin elves wrestling in the snow over whether a candy cane counts as a hardware security token. You walk past them toward the workshop's internal routing portal.

A digital bouncer slams the door in your face with a blunt 403 Forbidden. Fortunately, whoever configured it must have been half-asleep in a snowbank, because the server's error response practically shouts a hint about what secret password-header it's looking for. Help these baffled elves figure out what paperwork the bouncer wants to see.`
const hint2 = `inspect the full response to the rejected request for the password header the server expects.`

const story3 = `--- Level 3: Reindeer Protocol Probe ---

December 6th, 04:22 PM.

Moving away from the courtyard to the snowy runway, Rudolph's smart-collar is blinking HTTP status codes in Morse and a sleigh-tug drone has parked itself sideways in a snowdrift. You duck into the main sleigh telemetry shed, where the terminal coldly rejects standard web traffic with a 400 Bad Request.

The attackers patched the visible user interface, but an over-caffeinated elf left backend API responses and hidden code comments lying around that leak clues about their custom protocol. Gently poke the machinery and see what falls out for the sleigh crew.`

const hint3 = `inspect the page's hidden comments or see how the endpoint responds to alternate requests.`

const story4 = `--- Level 4: The White-Space Blizzard ---

December 9th, 08:05 AM.

Leaving the runway behind for the warm breakroom, a dot-matrix printer is screeching nonstop, spitting out reams of suspiciously terrible elf poetry about sugarplums and tax compliance. Even the North Pole Poet Laureate swears he didn't write it.

Intercepted logs confirm the intruders communicated through this innocent-looking text file. Between the paragraphs of the elven story, there is suspicious whitespace hiding where nothing visible belongs, and the poor Poet Laureate could really use a hand checking what is tucked into those blank spaces.`

const hint4 = `inspect the whitespace between paragraphs closely; the blank spaces may be hiding a message.`

const story5 = `--- Level 5: Exif-Mas Photo Inspection ---

December 12th, 01:41 PM.

Heading upstairs from the breakroom to Santa's office, someone has replaced the wallpaper on his main terminal screen with workshop_remodel.jpg, a snowy night scene showing a wooden cabin strung with colorful lights, pine trees, a crescent moon, a snowman, and a bold "NORTH POLE WORKSHOP - REMODEL" banner across the top. Santa is taking it surprisingly personally, mostly because the attackers called a cozy cabin with a snowman a "remodel" and rearranged his desktop icons.

The attackers left the image behind, forgetting that digital files often carry extra metadata written outside what you see on screen. Santa already tried squinting at the snowman upside down, so help him check what is tucked away in the file's metadata.`

const hint5 = `inspect the properties and embedded metadata of workshop_remodel.jpg for a hidden note.`

const story6 = `--- Level 6: Packet Snowstorm ---

December 15th, 11:18 PM.

Taking the freight elevator down from Santa's office into the humming underground NOC, the IDS siren finally goes off, though it takes five minutes to realize it wasn't just a wrapping-paper robot accidentally DDoSing the breakroom microwave again. The North Pole's automated network capture caught live traffic right as data exfiltration began.

Millions of packets flew across the wire, and in classic rush-job fashion, the attackers transferred stolen files out in the open without locking down the stream. The NOC elves are already lost in the snowdrifts, hoping someone can follow those footprints through the PCAP blizzard.`

const hint6 = `look for unencrypted conversations in the captured traffic to find what the attackers transferred.`

const story7 = `--- Level 7: The Grinch's Multi-Layer Cipher ---

December 18th, 06:09 PM.

Climbing all the way back up from the underground bunker to the icy rooftop radio tower, a weather-balloon antenna, currently thawed out with a hairdryer and three mugs of hot cocoa, has picked up intercepted radio signals broadcasting pure nonsense from the syndicate.

They boasted online about their "unbreakable custom cryptography," which turns out to be nothing more than ancient classical ciphers wrapped inside multiple layers of encoding like a Russian nesting doll. Help these baffled elves peel back the wrappers and see what is actually inside.`

const hint7 = `peel back each encoding layer, watching for changing character patterns that reveal the classical cipher underneath.`

const story8 = `--- Level 8: Bad RSA Secret Santa ---

December 20th, 03:53 PM.

Coming down from the roof into the cramped comms vault beside the supply closet, the Head Elf has finally emerged wearing a garland like a tactical bandolier to confess: emergency recovery comms are locked behind RSA encryption generated under a strict "pick two primes you can remember after three eggnogs" policy from an outdated 1998 toy catalogue.

The math is frail, the entropy is tragic, and with a bit of factoring help from you, the workshop might finally get that lock open.`

const hint8 = `factor the public modulus to recover its primes and rebuild the private key.`

const story9 = `--- Level 9: Elf-ware.exe - The Trojan Workshop ---

December 22nd, 09:16 PM.

Moving over to the glitter and tinsel assembly line, half the crew downloaded optimize_toys.exe because a popup promised "400% faster glitter application and zero tinsel tangles." Now the conveyor belts are aggressively blasting polka music while a rogue binary phones home from every elf workstation.

It's a trap, obviously, though the assembly-line elves are mostly just trying to make the polka stop. Take a look inside the compiled code and see what secrets it has been hoarding in memory.`

const hint9 = `inspect optimize_toys.exe with a static analyzer to see what the program checks under the hood.`

const story10 = `--- Level 10: Ransomware Rescue - The Final Kill-Switch ---

December 24th, 11:42 PM.

Rushing out from the assembly line onto the open sleigh launch tarmac with eighteen minutes to midnight, Santa's automated sleigh is hovering three feet off the snow making dial-up modem noises while eight very confused reindeer wait in hi-vis safety vests.

This is it: the master ransomware binary holding the sleigh and the Master Delivery Schedule hostage. The attackers packed the executable tight and threw in anti-debugging tricks to keep everyone guessing. Every elf on the runway is crossing their mittens -- unpack this digital beast, slip past its evasion checks, and reach the emergency kill-switch in time for Christmas.`

const hint10 = `unpack the binary first, then trace the code that guards the final emergency kill-switch.`
