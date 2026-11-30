package level

const hint1 = `press F12 (or right-click -> Inspect) and peek under Cookies in the Application or Storage tab -- Santa left a secret cookie sitting right there in the jar.`

const hint2 = `press F12, open the Network tab, and refresh the sleigh portal. Click the grumpy 403 request and check the Response Headers to see what secret holiday pass the bouncer is asking you to send back.`

const hint3 = `try peeking behind the wrapping paper with Ctrl+U for hidden HTML comments, or poke the sleigh endpoint with different HTTP methods like OPTIONS or HEAD to see what custom routing header falls out.`

const hint4 = `take a closer look at that elf poetry -- it has secrets hidden in the snowdrifts at the end of each line. Open the file with "Render Whitespace" turned on, or decode it as whitespace steganography where spaces are 0s and tabs are 1s.`

const hint5 = `remember that digital holiday snapshots carry a secret gift tag on the back. Run exiftool (or check the file's strings) on workshop_remodel.jpg to read the hidden metadata.`

const hint6 = `open the snowstorm capture in Wireshark and filter for plain unencrypted traffic like http or ftp. Right-click a matching packet and Follow TCP/HTTP Stream to unwrap what the attackers sneaked out.`

const hint7 = `treat it like a Christmas nesting doll: spot the outer layer (trailing '=' means Base64, 0-9/a-f pairs mean Hex), decode it, and repeat until a classic cipher pops out. CyberChef's Magic wand is an elf's best friend here.`

const hint8 = `remember the elves' eggnog-fueled RSA key used a tiny modulus N. Toss N into FactorDB or Python's sympy to split it into primes p and q, rebuild the private key, and unwrap the message.`

const hint9 = `there's no need to run that polka-blasting trap -- drop optimize_toys.exe into Ghidra, Cutter, or IDA, find the main function, and watch what stored secret it compares against.`

const hint10 = `check if the strings look frozen and the imports look weirdly empty -- if so, the binary is bundled up in a packer like UPX. Unpack it first, open it in a decompiler, and check for anti-debug tricks or XOR loops guarding the final kill-switch.`

var hints = [11]string{
	"",
	hint1, hint2, hint3, hint4, hint5,
	hint6, hint7, hint8, hint9, hint10,
}
