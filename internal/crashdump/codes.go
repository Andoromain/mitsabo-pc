package crashdump

// Code décrit un code d'arrêt (BugCheck) Windows.
type Code struct {
	Name    string `json:"name"`
	Meaning string `json:"meaning"` // explication simple
	Advice  string `json:"advice"`  // que faire
	Suspect string `json:"suspect"` // pilote, RAM, disque, matériel, système
	// AddrParam : numéro (1 à 4) du paramètre qui contient l'adresse fautive, 0 sinon.
	AddrParam int `json:"-"`
}

// Codes connus (les plus fréquents en maintenance).
var Codes = map[uint32]Code{
	0x0000000A: {"IRQL_NOT_LESS_OR_EQUAL", "Un pilote a accédé à une zone mémoire interdite.", "Mettre à jour le pilote en cause (souvent réseau, Wi-Fi, graphique, antivirus). Si aucun pilote n'apparaît : tester la RAM.", "pilote", 4},
	0x0000001A: {"MEMORY_MANAGEMENT", "Erreur grave dans la gestion de la mémoire.", "Tester la RAM (test mémoire Windows ou MemTest86), retirer les barrettes une par une. Vérifier aussi le disque.", "RAM", 0},
	0x0000001E: {"KMODE_EXCEPTION_NOT_HANDLED", "Un pilote a provoqué une exception non gérée.", "Mettre à jour ou désinstaller le pilote en cause. Vérifier les logiciels récemment installés.", "pilote", 2},
	0x00000019: {"BAD_POOL_HEADER", "Corruption de la mémoire du noyau (pool).", "Souvent un pilote défectueux (antivirus, VPN, pilote réseau). Tester la RAM si cela se répète.", "pilote", 0},
	0x00000024: {"NTFS_FILE_SYSTEM", "Problème dans le système de fichiers NTFS.", "Lancer une vérification du disque (chkdsk) et contrôler la santé SMART.", "disque", 0},
	0x0000002E: {"DATA_BUS_ERROR", "Erreur matérielle sur le bus mémoire.", "Tester la RAM ; vérifier la carte mère.", "RAM", 0},
	0x0000003B: {"SYSTEM_SERVICE_EXCEPTION", "Une exception s'est produite dans un appel système (souvent un pilote).", "Mettre à jour le pilote en cause, en particulier graphique. Lancer DISM puis SFC.", "pilote", 2},
	0x0000003D: {"INTERRUPT_EXCEPTION_NOT_HANDLED", "Exception non gérée pendant une interruption.", "Mettre à jour les pilotes et le BIOS.", "pilote", 0},
	0x0000004E: {"PFN_LIST_CORRUPT", "Liste des pages mémoire corrompue.", "Tester la RAM ; mettre à jour les pilotes.", "RAM", 0},
	0x00000050: {"PAGE_FAULT_IN_NONPAGED_AREA", "Accès à une adresse mémoire invalide.", "Tester la RAM ; mettre à jour le pilote en cause ; vérifier l'antivirus.", "RAM / pilote", 3},
	0x0000007A: {"KERNEL_DATA_INPAGE_ERROR", "Impossible de relire des données du fichier d'échange sur le disque.", "Vérifier la santé SMART du disque et les câbles ; lancer chkdsk. Sauvegarder les données.", "disque", 0},
	0x0000007B: {"INACCESSIBLE_BOOT_DEVICE", "Windows ne trouve plus le disque de démarrage.", "Vérifier le mode SATA (AHCI/RAID) dans le BIOS, le disque et les câbles.", "disque", 0},
	0x0000007E: {"SYSTEM_THREAD_EXCEPTION_NOT_HANDLED", "Un pilote a planté dans un thread système.", "Mettre à jour ou désinstaller le pilote en cause.", "pilote", 2},
	0x0000007F: {"UNEXPECTED_KERNEL_MODE_TRAP", "Erreur matérielle ou de pilote (souvent surchauffe ou RAM).", "Vérifier températures et ventilation, tester la RAM, désactiver l'overclocking.", "matériel", 0},
	0x0000008E: {"KERNEL_MODE_EXCEPTION_NOT_HANDLED", "Exception non gérée en mode noyau.", "Tester la RAM et mettre à jour les pilotes.", "RAM / pilote", 2},
	0x0000009C: {"MACHINE_CHECK_EXCEPTION", "Le processeur a signalé une erreur matérielle.", "Vérifier températures, alimentation, désactiver l'overclocking.", "matériel", 0},
	0x0000009F: {"DRIVER_POWER_STATE_FAILURE", "Un pilote n'a pas répondu lors d'une mise en veille ou d'un réveil.", "Mettre à jour le pilote en cause (souvent réseau, USB, graphique) ; désactiver le démarrage rapide.", "pilote", 0},
	0x000000A0: {"INTERNAL_POWER_ERROR", "Erreur dans la gestion de l'alimentation.", "Mettre à jour BIOS et pilotes chipset ; désactiver la mise en veille prolongée.", "système", 0},
	0x000000BE: {"ATTEMPTED_WRITE_TO_READONLY_MEMORY", "Un pilote a tenté d'écrire dans une mémoire en lecture seule.", "Mettre à jour ou désinstaller le pilote en cause.", "pilote", 0},
	0x000000C2: {"BAD_POOL_CALLER", "Un pilote a mal utilisé la mémoire du noyau.", "Mettre à jour le pilote en cause (antivirus, VPN, réseau).", "pilote", 0},
	0x000000C4: {"DRIVER_VERIFIER_DETECTED_VIOLATION", "Le vérificateur de pilotes a détecté une erreur.", "Le pilote en cause est fautif ; désactiver le vérificateur (verifier /reset) après diagnostic.", "pilote", 0},
	0x000000C5: {"DRIVER_CORRUPTED_EXPOOL", "Un pilote a corrompu la mémoire du noyau.", "Mettre à jour ou désinstaller le pilote en cause.", "pilote", 4},
	0x000000D1: {"DRIVER_IRQL_NOT_LESS_OR_EQUAL", "Un pilote a accédé à une mémoire invalide (très souvent réseau, Wi-Fi, USB ou graphique).", "Mettre à jour le pilote en cause depuis le site du fabricant du PC.", "pilote", 4},
	0x000000D5: {"DRIVER_PAGE_FAULT_IN_FREED_SPECIAL_POOL", "Un pilote a utilisé une mémoire déjà libérée.", "Mettre à jour le pilote en cause.", "pilote", 3},
	0x000000EA: {"THREAD_STUCK_IN_DEVICE_DRIVER", "Le pilote graphique est resté bloqué.", "Mettre à jour le pilote graphique ; vérifier la carte graphique et son alimentation.", "graphique", 0},
	0x000000EF: {"CRITICAL_PROCESS_DIED", "Un processus vital de Windows s'est arrêté.", "Lancer DISM puis SFC ; vérifier le disque ; analyse antivirus.", "système", 0},
	0x000000F4: {"CRITICAL_OBJECT_TERMINATION", "Un processus critique s'est arrêté, souvent à cause du disque.", "Vérifier la santé SMART et les câbles du disque ; lancer chkdsk.", "disque", 0},
	0x000000FC: {"ATTEMPTED_EXECUTE_OF_NOEXECUTE_MEMORY", "Un pilote a tenté d'exécuter du code dans une zone protégée.", "Mettre à jour le pilote en cause ; analyse antivirus.", "pilote", 0},
	0x00000101: {"CLOCK_WATCHDOG_TIMEOUT", "Un cœur du processeur ne répond plus.", "Vérifier températures, BIOS, désactiver l'overclocking ; peut indiquer un processeur défaillant.", "matériel", 0},
	0x00000109: {"CRITICAL_STRUCTURE_CORRUPTION", "Structure du noyau modifiée (pilote, RAM ou logiciel malveillant).", "Tester la RAM, analyse antivirus, désinstaller les outils de bas niveau.", "RAM / pilote", 0},
	0x00000116: {"VIDEO_TDR_FAILURE", "Le pilote graphique n'a pas pu être relancé.", "Mettre à jour ou réinstaller proprement le pilote graphique ; vérifier températures et alimentation de la carte graphique.", "graphique", 2},
	0x00000117: {"VIDEO_TDR_TIMEOUT_DETECTED", "La carte graphique a cessé de répondre.", "Mettre à jour le pilote graphique ; vérifier la surchauffe.", "graphique", 2},
	0x00000119: {"VIDEO_SCHEDULER_INTERNAL_ERROR", "Erreur interne du planificateur graphique.", "Mettre à jour le pilote graphique.", "graphique", 0},
	0x00000124: {"WHEA_UNCORRECTABLE_ERROR", "Erreur matérielle non corrigible (processeur, RAM, carte mère, surchauffe).", "Vérifier températures et alimentation, désactiver l'overclocking, tester la RAM, mettre à jour le BIOS.", "matériel", 0},
	0x00000127: {"PAGE_NOT_ZERO", "Page mémoire corrompue.", "Tester la RAM.", "RAM", 0},
	0x0000012B: {"FAULTY_HARDWARE_CORRUPTED_PAGE", "Corruption mémoire due au matériel.", "Tester et remplacer la RAM défectueuse.", "RAM", 0},
	0x00000133: {"DPC_WATCHDOG_VIOLATION", "Un pilote a bloqué le système trop longtemps (souvent stockage/SSD ou pilote SATA).", "Mettre à jour le firmware du SSD et le pilote de stockage (AHCI/RST/NVMe).", "pilote / disque", 0},
	0x00000139: {"KERNEL_SECURITY_CHECK_FAILURE", "Corruption détectée d'une structure du noyau.", "Mettre à jour les pilotes ; tester la RAM ; DISM puis SFC.", "pilote", 0},
	0x0000013A: {"KERNEL_MODE_HEAP_CORRUPTION", "Corruption du tas du noyau par un pilote.", "Mettre à jour le pilote en cause.", "pilote", 0},
	0x00000154: {"UNEXPECTED_STORE_EXCEPTION", "Erreur dans le magasin mémoire, souvent liée au disque.", "Vérifier la santé SMART, le firmware du SSD ; désactiver le démarrage rapide.", "disque", 0},
	0x00000161: {"LIVE_SYSTEM_DUMP", "Vidage pris en direct (diagnostic), pas un plantage.", "Aucune action : ce fichier a été créé volontairement.", "aucun", 0},
	0x000001A5: {"USB_DRIVER", "Erreur d'un pilote USB.", "Mettre à jour le pilote du contrôleur USB et du périphérique ; débrancher les périphériques USB.", "pilote", 0},
	0x000001C8: {"MANUALLY_INITIATED_POWER_BUTTON_HOLD", "Le bouton d'alimentation a été maintenu (arrêt forcé).", "Pas un défaut en soi : chercher pourquoi le PC était figé.", "aucun", 0},
	0x00000144: {"BUGCODE_USB3_DRIVER", "Erreur du pilote USB 3.", "Mettre à jour le pilote USB 3 / chipset.", "pilote", 0},
	0x0000010E: {"VIDEO_MEMORY_MANAGEMENT_INTERNAL", "Erreur de gestion mémoire graphique.", "Mettre à jour le pilote graphique.", "graphique", 0},
	0x00000000: {"AUCUN (vidage pris en direct)", "Fichier créé pendant que Windows fonctionnait (outil de diagnostic), pas un plantage.", "Aucune action.", "aucun", 0},
	0x000000E2: {"MANUALLY_INITIATED_CRASH", "Plantage provoqué volontairement.", "Aucune action.", "aucun", 0},
}

// Describe renvoie la description d'un code (même inconnu).
func Describe(code uint32) Code {
	if c, ok := Codes[code]; ok {
		return c
	}
	return Code{Name: "Code inconnu", Meaning: "Code d'arrêt peu courant.", Advice: "Rechercher le code sur learn.microsoft.com (Bug Check Code Reference) ; mettre à jour pilotes et BIOS.", Suspect: "inconnu"}
}
