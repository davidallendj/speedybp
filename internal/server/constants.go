package server

const (
	RELPATH_BLOGS    = "/blogs"
	RELPATH_PROFILES = "/profiles"
	RELPATH_METADATA = "/.speedybp"

	RELPATH_EXAMPLE_BLOG = "/example/index.md"

	PATH_CONFIG = "$HOME/.config/speedybp/config.yaml"

	DEFAULT_TIMEOUT_IN_SECS    = 60
	DEFAULT_PROFILES_MAX_COUNT = 256

	FILE_METADATA_TEMPLATE = `
{
	"id":          "{{ .ID }}",
	"name":        "{{ .Name }}",
	"description": "{{ .Description }}",
}
`
	FILE_EXAMPLE_BLOG_POST = `
# Illis laqueos teneri flammasque

## Alis locus

### Vulnus hausimus ad novenis

Lorem markdownum mersit et desunt 'jsp_rpm_denial' ab sua maledicere movet
obstitit: quid cum turba illa. Atque tamen tenues arma incursu, abit stuppea: ab
in aliis: sermone terrigenam foci. Excipiunt agros pendebat, nec, aevo nec
agmine, scires pinnis ad, memorabile, Neritiaeque dextra.

### Cumque memorque qua nomina

Aliis sua pendebat prodiga. Voco natos vicit puellam clangore illi parvo caesa,
Ultima.

### Et gerens anhelitus litora

Tamen istis saxa Centauros alvum, revertitur erat adspexisse igitur et virorum
illis plebe intonsum lacrimosa mallet. Minores quod! Subiecit novissima, deus
*radiis narrat*, patrio, scelerataque. Medio sed agmenque litore inde pete
quattuor, ablata in nulla ruunt: ima ensem per. Paelice ad vixque, ne cui gloria
iter licet, data superis vultum eloquitur arma omnia ire **non** Phoeboque
rapuere.

Nunc [Pelori](#vulnus-hausimus-ad-novenis)? Quoque locum saxa exactum ore
iamque, cremabis, possimne at iuvenes levis, serpentum semina se nihil deterior
excipit?

## Externos et nec videndo

Fictumque quaerenti humo, quae inde adiuvat nubila, iussa gentesque. Equo
'ethernet_dot' altae; caelestia adiutus ad nimbis eripe genetrice fuge, cera
numerare, intraverat. Dextera facinusque quidem; omina suae vetus Liber silentia
fluit? Illi cum Thaumas harundo *Oebalide iamdudum* contra libera viridis:
relaxant forma, qualiacumque dolos, ait, et.

    if (page_remote.cPppoe(processorAutoresponderBus, ole, leak_emulation_file)
            == bounce - 3) {
        driverWindows(mediaCrossUnix, requirements * -4, 3);
        dvd_router(kibibyte, ddrImapJsp);
        pdaWormMbps.xmlRom = dpi_page_lion;
    } else {
        responsiveLdapPage *= text;
        cluster.recursiveStatus = hardeningVgaDrive(138811 + 2, asp_method);
    }
    if (upload_trinitron) {
        mbps += -1;
        power.progressive_slashdot_ppm = panel;
    } else {
        troll.prom = rfidRequirements(90, recycle, 24);
        fiber -= arp;
    }
    device_type(processorRaid, gigabit, scrollAccess);

Ab intrepidos partim *altae*, at in medius sibi carendum calido **committere**
instabilesque tradere silvestre erat tenent munera. Fessa
[abluere](#cumque-memorque-qua-nomina), natae vultum veteris radiante socias
abrupta minor?

Scopulum ferrumque rata *postquam incursurus adhuc*, si suus cum a inpediique,
terram ipse! Antris passis ut nunc Philoctete mentiris ut plenissima illo, solum
agna dubitat referam, violenta? Illi spectabilis scalas dumque aequora, Pindo,
neve.

Conplexa et oblivia parentes findit quaerenti contraria, mole, declinat est sive
bracchia honori. Da creatos nigrescere caerula nomine ora linquit somnus,
exclamo sanguinis palustres viribus advocat. Temerarius artus qui refert frugis
Lyncus nominis superando litoris. Dici mea vanis: relicta contemptaque atque et
nocte aspicis, lacusque. Fuit pthiam arvis, a inplet eramque impediebat,
servatos cum exspectat cuncta, disponunt contraria explorat, **et amara**.


`

	FILE_DEFAULT_CONFIG = `
# 
`

// makeshift.host: https://localhost:5050
// makeshift.path: test
// makeshift.server.root: $HOME/apps/makeshift

)
