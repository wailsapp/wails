---
title: "Composants"
description: "Tous les composants FluidUI, avec une illustration, un exemple et leur API."
slug: "experimental/fluidui/reference/components"
sourcePath: "experimental/fluidui/reference/components/index.md"
---

Tous les composants se trouvent dans le paquet `github.com/wailsapp/wails/v3/pkg/fluidui` et s’affichent correctement avec chaque thème. Chaque page présente le composant en fonctionnement, le code Go qui l’a créé et son API. Pour les voir tous à la fois, créez la [galerie de composants](/experimental/fluidui/components/).

## Actions

@cards{cols="3"}
[Bouton](/experimental/fluidui/reference/components/button/)
![Sept boutons : Par défaut, Secondaire, Contour, Fantôme, Destructif, un Lien affiché sous forme de texte coloré et un bouton Désactivé grisé, puis une rangée de boutons avec des icônes et une ligne indiquant combien de fois l’un d’eux a été actionné](/assets/fluidui/reference/button-dark.webp?theme=dark)
![Sept boutons : Par défaut, Secondaire, Contour, Fantôme, Destructif, un Lien affiché sous forme de texte coloré et un bouton Désactivé grisé, puis une rangée de boutons avec des icônes et une ligne indiquant combien de fois l’un d’eux a été actionné](/assets/fluidui/reference/button-light.webp?theme=light)
---
[Groupe de boutons](/experimental/fluidui/reference/components/button-group/)
![Une rangée groupée de trois boutons secondaires, Liste, Grille et Tableau, séparés par de fines lignes ; un second groupe comprenant le libellé Zoom et deux boutons composés uniquement d’une icône ; et une ligne indiquant Choisissez une disposition](/assets/fluidui/reference/button-group-dark.webp?theme=dark)
![Une rangée groupée de trois boutons secondaires, Liste, Grille et Tableau, séparés par de fines lignes ; un second groupe comprenant le libellé Zoom et deux boutons composés uniquement d’une icône ; et une ligne indiquant Choisissez une disposition](/assets/fluidui/reference/button-group-light.webp?theme=light)
---
[Bouton bascule](/experimental/fluidui/reference/components/toggle/)
![Trois boutons bascule avec contour sur une même rangée, Gras, Italique (activé) et Souligné représenté uniquement par une icône, au-dessus d’une ligne indiquant Gras est désactivé](/assets/fluidui/reference/toggle-dark.webp?theme=dark)
![Trois boutons bascule avec contour sur une même rangée, Gras, Italique (activé) et Souligné représenté uniquement par une icône, au-dessus d’une ligne indiquant Gras est désactivé](/assets/fluidui/reference/toggle-light.webp?theme=light)
---
[Groupe de boutons bascule](/experimental/fluidui/reference/components/toggle-group/)
![Une rangée groupée de trois boutons bascule avec contour et icônes, Gauche (activé et teinté), Centre et Droite, au-dessus de la ligne Alignement : gauche, puis une seconde rangée comprenant Gras, Italique et Souligné, avec Gras et Italique activés](/assets/fluidui/reference/toggle-group-dark.webp?theme=dark)
![Une rangée groupée de trois boutons bascule avec contour et icônes, Gauche (activé et teinté), Centre et Droite, au-dessus de la ligne Alignement : gauche, puis une seconde rangée comprenant Gras, Italique et Souligné, avec Gras et Italique activés](/assets/fluidui/reference/toggle-group-light.webp?theme=light)
---
[Maintenir pour confirmer](/experimental/fluidui/reference/components/hold-to-confirm/)
![Un bouton rouge Supprimer le projet au-dessus d’une ligne indiquant Maintenez enfoncé pour supprimer](/assets/fluidui/reference/hold-to-confirm-dark.webp?theme=dark)
![Un bouton rouge Supprimer le projet au-dessus d’une ligne indiquant Maintenez enfoncé pour supprimer](/assets/fluidui/reference/hold-to-confirm-light.webp?theme=light)
@end

## Formulaires

@cards{cols="3"}
[Champ de saisie](/experimental/fluidui/reference/components/input/)
![Un champ de texte intitulé Votre nom avec le texte indicatif Ada Lovelace et une ligne de salutation en dessous, ainsi qu’un champ E-mail contenant ada@example, accompagné d’un libellé et entouré en rouge pour signaler qu’il est non valide](/assets/fluidui/reference/input-dark.webp?theme=dark)
![Un champ de texte intitulé Votre nom avec le texte indicatif Ada Lovelace et une ligne de salutation en dessous, ainsi qu’un champ E-mail contenant ada@example, accompagné d’un libellé et entouré en rouge pour signaler qu’il est non valide](/assets/fluidui/reference/input-light.webp?theme=light)
---
[Libellé](/experimental/fluidui/reference/components/label/)
![Le libellé Adresse e-mail au-dessus d’un champ de texte vide contenant le texte indicatif name@example.com](/assets/fluidui/reference/label-dark.webp?theme=dark)
![Le libellé Adresse e-mail au-dessus d’un champ de texte vide contenant le texte indicatif name@example.com](/assets/fluidui/reference/label-light.webp?theme=light)
---
[Champ](/experimental/fluidui/reference/components/field/)
![Trois champs : E-mail avec un astérisque indiquant qu’il est obligatoire, un champ de saisie et une description en dessous ; Nom d’utilisateur avec un champ de saisie entouré en rouge et un message rouge en dessous ; et Notifications avec un interrupteur à côté de son libellé](/assets/fluidui/reference/field-dark.webp?theme=dark)
![Trois champs : E-mail avec un astérisque indiquant qu’il est obligatoire, un champ de saisie et une description en dessous ; Nom d’utilisateur avec un champ de saisie entouré en rouge et un message rouge en dessous ; et Notifications avec un interrupteur à côté de son libellé](/assets/fluidui/reference/field-light.webp?theme=light)
---
[Zone de texte](/experimental/fluidui/reference/components/textarea/)
![Une zone de texte intitulée Message, avec un texte indicatif et une poignée de redimensionnement, ainsi qu’une ligne en dessous indiquant 0 caractères](/assets/fluidui/reference/textarea-dark.webp?theme=dark)
![Une zone de texte intitulée Message, avec un texte indicatif et une poignée de redimensionnement, ainsi qu’une ligne en dessous indiquant 0 caractères](/assets/fluidui/reference/textarea-light.webp?theme=light)
---
[Groupe de saisie](/experimental/fluidui/reference/components/input-group/)
![Un contrôle groupé comprenant le texte https:// à gauche, un champ avec le texte indicatif example.com et un bouton Ouvrir à droite, au-dessus de la ligne Saisissez une adresse](/assets/fluidui/reference/input-group-dark.webp?theme=dark)
![Un contrôle groupé comprenant le texte https:// à gauche, un champ avec le texte indicatif example.com et un bouton Ouvrir à droite, au-dessus de la ligne Saisissez une adresse](/assets/fluidui/reference/input-group-light.webp?theme=light)
---
[Champ numérique](/experimental/fluidui/reference/components/number-input/)
![Deux champs numériques : le premier affiche 240 avec une liste déroulante d’unités px, et le second 0.3 avec le suffixe s, au-dessus de la ligne Largeur : 240px](/assets/fluidui/reference/number-input-dark.webp?theme=dark)
![Deux champs numériques : le premier affiche 240 avec une liste déroulante d’unités px, et le second 0.3 avec le suffixe s, au-dessus de la ligne Largeur : 240px](/assets/fluidui/reference/number-input-light.webp?theme=light)
---
[Champ de recherche](/experimental/fluidui/reference/components/search-field/)
![Un champ de recherche avec une icône en forme de loupe, le texte indicatif Rechercher un fichier et, à droite, des chevrons précédent et suivant, au-dessus d’une ligne d’état indiquant 5 fichiers](/assets/fluidui/reference/search-field-dark.webp?theme=dark)
![Un champ de recherche avec une icône en forme de loupe, le texte indicatif Rechercher un fichier et, à droite, des chevrons précédent et suivant, au-dessus d’une ligne d’état indiquant 5 fichiers](/assets/fluidui/reference/search-field-light.webp?theme=light)
---
[Saisie OTP](/experimental/fluidui/reference/components/input-otp/)
![Six cases de code réparties en deux groupes de trois, les trois premières contenant 4, 2 et 8, au-dessus de la ligne Saisissez le code à six chiffres](/assets/fluidui/reference/input-otp-dark.webp?theme=dark)
![Six cases de code réparties en deux groupes de trois, les trois premières contenant 4, 2 et 8, au-dessus de la ligne Saisissez le code à six chiffres](/assets/fluidui/reference/input-otp-light.webp?theme=light)
---
[Saisie d’étiquettes](/experimental/fluidui/reference/components/tag-input/)
![Un champ Sujets avec une description sous son libellé et trois étiquettes, go, gpu et desktop, chacune dotée d’un bouton de suppression, suivies d’une zone vide permettant d’en ajouter une autre](/assets/fluidui/reference/tag-input-dark.webp?theme=dark)
![Un champ Sujets avec une description sous son libellé et trois étiquettes, go, gpu et desktop, chacune dotée d’un bouton de suppression, suivies d’une zone vide permettant d’en ajouter une autre](/assets/fluidui/reference/tag-input-light.webp?theme=light)
---
[Case à cocher](/experimental/fluidui/reference/components/checkbox/)
![Trois cases à cocher avec libellé : Accepter les conditions générales, non cochée ; M’envoyer les actualités du produit, cochée ; et Tout sélectionner, avec un tiret indiquant un état indéterminé, au-dessus d’un bouton Continuer grisé](/assets/fluidui/reference/checkbox-dark.webp?theme=dark)
![Trois cases à cocher avec libellé : Accepter les conditions générales, non cochée ; M’envoyer les actualités du produit, cochée ; et Tout sélectionner, avec un tiret indiquant un état indéterminé, au-dessus d’un bouton Continuer grisé](/assets/fluidui/reference/checkbox-light.webp?theme=light)
---
[Interrupteur](/experimental/fluidui/reference/components/switch/)
![Un interrupteur intitulé Mode avion et désactivé, la ligne Le mode avion est désactivé, ainsi qu’un second interrupteur intitulé Wi-Fi et activé](/assets/fluidui/reference/switch-dark.webp?theme=dark)
![Un interrupteur intitulé Mode avion et désactivé, la ligne Le mode avion est désactivé, ainsi qu’un second interrupteur intitulé Wi-Fi et activé](/assets/fluidui/reference/switch-light.webp?theme=light)
---
[Groupe de boutons radio](/experimental/fluidui/reference/components/radio-group/)
![Quatre options radio, Starter (sélectionnée), Pro, Team et Enterprise grisée, au-dessus de la ligne Offre : Starter](/assets/fluidui/reference/radio-group-dark.webp?theme=dark)
![Quatre options radio, Starter (sélectionnée), Pro, Team et Enterprise grisée, au-dessus de la ligne Offre : Starter](/assets/fluidui/reference/radio-group-light.webp?theme=light)
---
[Liste de sélection](/experimental/fluidui/reference/components/select/)
![Une liste de sélection affichant Banane, avec son menu contextuel ouvert en dessous et proposant Pomme, Banane (cochée), Cerise et Raisin](/assets/fluidui/reference/select-dark.webp?theme=dark)
![Une liste de sélection affichant Banane, avec son menu contextuel ouvert en dessous et proposant Pomme, Banane (cochée), Cerise et Raisin](/assets/fluidui/reference/select-light.webp?theme=light)
---
[Liste de sélection native](/experimental/fluidui/reference/components/native-select/)
![Une liste déroulante avec le texte indicatif Choisissez une langue et un chevron, au-dessus de la ligne Sélectionnez une langue](/assets/fluidui/reference/native-select-dark.webp?theme=dark)
![Une liste déroulante avec le texte indicatif Choisissez une langue et un chevron, au-dessus de la ligne Sélectionnez une langue](/assets/fluidui/reference/native-select-light.webp?theme=light)
---
[Zone de liste modifiable](/experimental/fluidui/reference/components/combobox/)
![Une zone de liste modifiable avec le texte indicatif Rechercher un framework et sa liste ouverte en dessous, affichant Wails, Gio, Ebitengine et Fyne](/assets/fluidui/reference/combobox-dark.webp?theme=dark)
![Une zone de liste modifiable avec le texte indicatif Rechercher un framework et sa liste ouverte en dessous, affichant Wails, Gio, Ebitengine et Fyne](/assets/fluidui/reference/combobox-light.webp?theme=light)
---
[Curseur](/experimental/fluidui/reference/components/slider/)
![Deux curseurs horizontaux, le premier réglé sur 40 sur 100 avec la ligne Volume : 40 en dessous, le second placé un peu avant le premier tiers de sa piste](/assets/fluidui/reference/slider-dark.webp?theme=dark)
![Deux curseurs horizontaux, le premier réglé sur 40 sur 100 avec la ligne Volume : 40 en dessous, le second placé un peu avant le premier tiers de sa piste](/assets/fluidui/reference/slider-light.webp?theme=light)
---
[Molette](/experimental/fluidui/reference/components/dial/)
![Une molette ronde réglée au milieu, à côté du texte Taille du pinceau : 50](/assets/fluidui/reference/dial-dark.webp?theme=dark)
![Une molette ronde réglée au milieu, à côté du texte Taille du pinceau : 50](/assets/fluidui/reference/dial-light.webp?theme=light)
---
[Sélecteur de date](/experimental/fluidui/reference/components/date-picker/)
![Un bouton intitulé Choisir une date d’échéance, avec une fenêtre contextuelle de calendrier ouverte en dessous affichant octobre 2026, au-dessus de la ligne Aucune date choisie](/assets/fluidui/reference/date-picker-dark.webp?theme=dark)
![Un bouton intitulé Choisir une date d’échéance, avec une fenêtre contextuelle de calendrier ouverte en dessous affichant octobre 2026, au-dessus de la ligne Aucune date choisie](/assets/fluidui/reference/date-picker-light.webp?theme=light)
---
[Calendrier](/experimental/fluidui/reference/components/calendar/)
![Un calendrier d’octobre 2026 avec des listes déroulantes pour le mois et l’année, et les jours 12 à 16 mis en évidence comme plage, au-dessus de la ligne Choisir une plage](/assets/fluidui/reference/calendar-dark.webp?theme=dark)
![Un calendrier d’octobre 2026 avec des listes déroulantes pour le mois et l’année, et les jours 12 à 16 mis en évidence comme plage, au-dessus de la ligne Choisir une plage](/assets/fluidui/reference/calendar-light.webp?theme=light)
---
[Sélecteur d’heure](/experimental/fluidui/reference/components/time-picker/)
![Un champ horaire affichant 07:30, au-dessus de la ligne Alarme à 07:30](/assets/fluidui/reference/time-picker-dark.webp?theme=dark)
![Un champ horaire affichant 07:30, au-dessus de la ligne Alarme à 07:30](/assets/fluidui/reference/time-picker-light.webp?theme=light)
---
[Sélecteur de couleur](/experimental/fluidui/reference/components/color-picker/)
![Un sélecteur de couleur avec un carré de saturation violet, un curseur de teinte et un champ hexadécimal affichant 7C3AED, au-dessus de la ligne Accentuation #7C3AED](/assets/fluidui/reference/color-picker-dark.webp?theme=dark)
![Un sélecteur de couleur avec un carré de saturation violet, un curseur de teinte et un champ hexadécimal affichant 7C3AED, au-dessus de la ligne Accentuation #7C3AED](/assets/fluidui/reference/color-picker-light.webp?theme=light)
@end

## Affichage

@cards{cols="3"}
[Texte](/experimental/fluidui/reference/components/text/)
![Trois lignes de texte : une phrase en style normal, une ligne plus grande en gras et une longue ligne tronquée par des points de suspension](/assets/fluidui/reference/text-dark.webp?theme=dark)
![Trois lignes de texte : une phrase en style normal, une ligne plus grande en gras et une longue ligne tronquée par des points de suspension](/assets/fluidui/reference/text-light.webp?theme=light)
---
[Typographie](/experimental/fluidui/reference/components/typography/)
![Un grand titre, un titre de section plus petit, un paragraphe d’introduction, du corps de texte, une citation en retrait et une note estompée, du plus grand au plus petit](/assets/fluidui/reference/typography-dark.webp?theme=dark)
![Un grand titre, un titre de section plus petit, un paragraphe d’introduction, du corps de texte, une citation en retrait et une note estompée, du plus grand au plus petit](/assets/fluidui/reference/typography-light.webp?theme=light)
---
[Badge](/experimental/fluidui/reference/components/badge/)
![Une rangée de quatre badges, Par défaut, Secondaire, Contour et Destructif, au-dessus d’une rangée de trois badges colorés : Expédié en vert, En cours d’examen en ambre et Bêta en violet](/assets/fluidui/reference/badge-dark.webp?theme=dark)
![Une rangée de quatre badges, Par défaut, Secondaire, Contour et Destructif, au-dessus d’une rangée de trois badges colorés : Expédié en vert, En cours d’examen en ambre et Bêta en violet](/assets/fluidui/reference/badge-light.webp?theme=light)
---
[Avatar](/experimental/fluidui/reference/components/avatar/)
![Trois avatars ronds de taille croissante affichant les initiales MK, AL et JR](/assets/fluidui/reference/avatar-dark.webp?theme=dark)
![Trois avatars ronds de taille croissante affichant les initiales MK, AL et JR](/assets/fluidui/reference/avatar-light.webp?theme=light)
---
[Groupe d’avatars](/experimental/fluidui/reference/components/avatar-group/)
![Un empilement superposé de quatre cercles, trois avec des initiales et un quatrième affichant +3, au-dessus d’une rangée de trois avatars distincts plus grands](/assets/fluidui/reference/avatar-group-dark.webp?theme=dark)
![Un empilement superposé de quatre cercles, trois avec des initiales et un quatrième affichant +3, au-dessus d’une rangée de trois avatars distincts plus grands](/assets/fluidui/reference/avatar-group-light.webp?theme=light)
---
[Touche de clavier](/experimental/fluidui/reference/components/kbd/)
![Deux lignes de texte, chacune suivie de touches : Enregistrer avec Ctrl et S, et Palette de commandes avec les touches Commande, Maj et P](/assets/fluidui/reference/kbd-dark.webp?theme=dark)
![Deux lignes de texte, chacune suivie de touches : Enregistrer avec Ctrl et S, et Palette de commandes avec les touches Commande, Maj et P](/assets/fluidui/reference/kbd-light.webp?theme=light)
---
[Icône](/experimental/fluidui/reference/components/icon/)
![Quatre icônes alignées : une loupe, un cœur rouge, un engrenage au trait fin et une étoile plus grande](/assets/fluidui/reference/icon-dark.webp?theme=dark)
![Quatre icônes alignées : une loupe, un cœur rouge, un engrenage au trait fin et une étoile plus grande](/assets/fluidui/reference/icon-light.webp?theme=light)
---
[Image](/experimental/fluidui/reference/components/image/)
![Une image en dégradé bleu, violet et bleu sarcelle, représentée deux fois avec des coins arrondis : une fois sous forme de large rectangle 16:9 et une fois sous forme de carré, tous deux recadrés pour remplir leur cadre ; à côté, un SVG représentant un cercle violet contenant une coche blanche](/assets/fluidui/reference/image-dark.webp?theme=dark)
![Une image en dégradé bleu, violet et bleu sarcelle, représentée deux fois avec des coins arrondis : une fois sous forme de large rectangle 16:9 et une fois sous forme de carré, tous deux recadrés pour remplir leur cadre ; à côté, un SVG représentant un cercle violet contenant une coche blanche](/assets/fluidui/reference/image-light.webp?theme=light)
---
[Dessin personnalisé](/experimental/fluidui/reference/components/custom/)
![Trois barres avec libellé, Stockage, 72 % utilisé, Mémoire, 35 % utilisée et Batterie, 90 % restante, chacune composée d’une piste grise arrondie remplie avec la couleur d’accentuation selon cette proportion](/assets/fluidui/reference/custom-dark.webp?theme=dark)
![Trois barres avec libellé, Stockage, 72 % utilisé, Mémoire, 35 % utilisée et Batterie, 90 % restante, chacune composée d’une piste grise arrondie remplie avec la couleur d’accentuation selon cette proportion](/assets/fluidui/reference/custom-light.webp?theme=light)
---
[Séparateur](/experimental/fluidui/reference/components/separator/)
![Un titre et un slogan, une ligne horizontale, puis en dessous trois liens, Documentation, Source et Blog, séparés par de courtes lignes verticales](/assets/fluidui/reference/separator-dark.webp?theme=dark)
![Un titre et un slogan, une ligne horizontale, puis en dessous trois liens, Documentation, Source et Blog, séparés par de courtes lignes verticales](/assets/fluidui/reference/separator-light.webp?theme=light)
---
[Squelette](/experimental/fluidui/reference/components/skeleton/)
![Un cercle gris avec, à côté, deux barres grises de longueurs différentes, formant l’ébauche d’un avatar avec un titre et un sous-titre](/assets/fluidui/reference/skeleton-dark.webp?theme=dark)
![Un cercle gris avec, à côté, deux barres grises de longueurs différentes, formant l’ébauche d’un avatar avec un titre et un sous-titre](/assets/fluidui/reference/skeleton-light.webp?theme=light)
---
[Indicateur d’activité](/experimental/fluidui/reference/components/spinner/)
![Un petit indicateur d’activité à côté du texte Synchronisation de votre bibliothèque](/assets/fluidui/reference/spinner-dark.webp?theme=dark)
![Un petit indicateur d’activité à côté du texte Synchronisation de votre bibliothèque](/assets/fluidui/reference/spinner-light.webp?theme=light)
---
[Progression](/experimental/fluidui/reference/components/progress/)
![Deux barres de progression avec des légendes : Importation des photos à 60 %, partiellement remplie, et Sauvegarde terminée, entièrement remplie](/assets/fluidui/reference/progress-dark.webp?theme=dark)
![Deux barres de progression avec des légendes : Importation des photos à 60 %, partiellement remplie, et Sauvegarde terminée, entièrement remplie](/assets/fluidui/reference/progress-light.webp?theme=light)
---
[Point d’état](/experimental/fluidui/reference/components/status-dot/)
![Quatre lignes comprenant chacune un point coloré et un libellé : un point ambre pour Compilation en cours, vert pour Tests réussis, rouge pour Échec du déploiement et gris pour Agent hors ligne](/assets/fluidui/reference/status-dot-dark.webp?theme=dark)
![Quatre lignes comprenant chacune un point coloré et un libellé : un point ambre pour Compilation en cours, vert pour Tests réussis, rouge pour Échec du déploiement et gris pour Agent hors ligne](/assets/fluidui/reference/status-dot-light.webp?theme=light)
---
[Alerte](/experimental/fluidui/reference/components/alert/)
![Deux bandeaux bordés : Modifications enregistrées avec une description, et Connexion impossible dans le style destructif rouge](/assets/fluidui/reference/alert-dark.webp?theme=dark)
![Deux bandeaux bordés : Modifications enregistrées avec une description, et Connexion impossible dans le style destructif rouge](/assets/fluidui/reference/alert-light.webp?theme=light)
---
[Notification](/experimental/fluidui/reference/components/notification/)
![Trois cartes de notification empilées : Mise à jour prête comme information, Importation terminée comme réussite et Stockage presque saturé comme avertissement, chacune avec un symbole et un bouton pour la fermer](/assets/fluidui/reference/notification-dark.webp?theme=dark)
![Trois cartes de notification empilées : Mise à jour prête comme information, Importation terminée comme réussite et Stockage presque saturé comme avertissement, chacune avec un symbole et un bouton pour la fermer](/assets/fluidui/reference/notification-light.webp?theme=light)
---
[État vide](/experimental/fluidui/reference/components/empty/)
![Une icône de dossier au-dessus du titre Aucun projet pour le moment, une ligne de description et un bouton Créer un projet, le tout centré](/assets/fluidui/reference/empty-dark.webp?theme=dark)
![Une icône de dossier au-dessus du titre Aucun projet pour le moment, une ligne de description et un bouton Créer un projet, le tout centré](/assets/fluidui/reference/empty-light.webp?theme=light)
---
[Carte](/experimental/fluidui/reference/components/card/)
![Une carte intitulée Offre Équipe avec un badge Populaire à droite, une description, un prix, une ligne sur le nombre de places et un bouton Choisir cette offre](/assets/fluidui/reference/card-dark.webp?theme=dark)
![Une carte intitulée Offre Équipe avec un badge Populaire à droite, une description, un prix, une ligne sur le nombre de places et un bouton Choisir cette offre](/assets/fluidui/reference/card-light.webp?theme=light)
---
[Élément](/experimental/fluidui/reference/components/item/)
![Deux lignes de liste : Documentation avec une icône et un contour, et Notes de version sans icône ni contour](/assets/fluidui/reference/item-dark.webp?theme=dark)
![Deux lignes de liste : Documentation avec une icône et un contour, et Notes de version sans icône ni contour](/assets/fluidui/reference/item-light.webp?theme=light)
---
[Rapport d’aspect](/experimental/fluidui/reference/components/aspect-ratio/)
![Une carte contenant le texte 16 : 9, plus large que haute, dans un rapport de 16 sur 9](/assets/fluidui/reference/aspect-ratio-dark.webp?theme=dark)
![Une carte contenant le texte 16 : 9, plus large que haute, dans un rapport de 16 sur 9](/assets/fluidui/reference/aspect-ratio-light.webp?theme=light)
@end

## Superpositions et menus

@cards{cols="3"}
[Boîte de dialogue](/experimental/fluidui/reference/components/dialog/)
![Une boîte de dialogue ouverte intitulée Modifier le profil, avec une description, un champ de saisie de texte et un bouton Terminé, au-dessus d’une fenêtre assombrie contenant le bouton Ouvrir la boîte de dialogue qui l’a ouverte](/assets/fluidui/reference/dialog-dark.webp?theme=dark)
![Une boîte de dialogue ouverte intitulée Modifier le profil, avec une description, un champ de saisie de texte et un bouton Terminé, au-dessus d’une fenêtre assombrie contenant le bouton Ouvrir la boîte de dialogue qui l’a ouverte](/assets/fluidui/reference/dialog-light.webp?theme=light)
---
[Boîte de dialogue d’alerte](/experimental/fluidui/reference/components/alert-dialog/)
![Une boîte de dialogue d’alerte ouverte demandant « Supprimer ce projet ? », avec un avertissement indiquant que cette action est irréversible et les boutons Annuler et Supprimer, au-dessus d’une fenêtre assombrie contenant un bouton Supprimer le projet](/assets/fluidui/reference/alert-dialog-dark.webp?theme=dark)
![Une boîte de dialogue d’alerte ouverte demandant « Supprimer ce projet ? », avec un avertissement indiquant que cette action est irréversible et les boutons Annuler et Supprimer, au-dessus d’une fenêtre assombrie contenant un bouton Supprimer le projet](/assets/fluidui/reference/alert-dialog-light.webp?theme=light)
---
[Panneau latéral](/experimental/fluidui/reference/components/sheet/)
![Un panneau ouvert sur le bord droit, intitulé Paramètres, avec une description, un champ de saisie du nom d’affichage, un interrupteur Notifications par e-mail activé et un bouton Enregistrer les modifications, au-dessus d’une fenêtre assombrie](/assets/fluidui/reference/sheet-dark.webp?theme=dark)
![Un panneau ouvert sur le bord droit, intitulé Paramètres, avec une description, un champ de saisie du nom d’affichage, un interrupteur Notifications par e-mail activé et un bouton Enregistrer les modifications, au-dessus d’une fenêtre assombrie](/assets/fluidui/reference/sheet-light.webp?theme=light)
---
[Tiroir](/experimental/fluidui/reference/components/drawer/)
![Un tiroir ouvert en bas de la fenêtre, au-dessus d’une fenêtre assombrie, avec une poignée de déplacement, le titre Objectif de mouvement quotidien, une description, un curseur et un bouton Terminé](/assets/fluidui/reference/drawer-dark.webp?theme=dark)
![Un tiroir ouvert en bas de la fenêtre, au-dessus d’une fenêtre assombrie, avec une poignée de déplacement, le titre Objectif de mouvement quotidien, une description, un curseur et un bouton Terminé](/assets/fluidui/reference/drawer-light.webp?theme=light)
---
[Fenêtre contextuelle](/experimental/fluidui/reference/components/popover/)
![Une fenêtre contextuelle ouverte sous un bouton Dimensions, avec l’en-tête Dimensions, une indication estompée et deux champs de saisie pour la largeur et la hauteur](/assets/fluidui/reference/popover-dark.webp?theme=dark)
![Une fenêtre contextuelle ouverte sous un bouton Dimensions, avec l’en-tête Dimensions, une indication estompée et deux champs de saisie pour la largeur et la hauteur](/assets/fluidui/reference/popover-light.webp?theme=light)
---
[Infobulle](/experimental/fluidui/reference/components/tooltip/)
![Un bouton Enregistrer avec, en dessous, une petite indication alignée sur son bord gauche et affichant Enregistrer le document (Ctrl+S), à côté d’un bouton Partager](/assets/fluidui/reference/tooltip-dark.webp?theme=dark)
![Un bouton Enregistrer avec, en dessous, une petite indication alignée sur son bord gauche et affichant Enregistrer le document (Ctrl+S), à côté d’un bouton Partager](/assets/fluidui/reference/tooltip-light.webp?theme=light)
---
[Carte au survol](/experimental/fluidui/reference/components/hover-card/)
![Une ligne affichant Publié par et un lien @wails, avec sous le lien une carte ouverte intitulée L’équipe Wails et une courte description](/assets/fluidui/reference/hover-card-dark.webp?theme=dark)
![Une ligne affichant Publié par et un lien @wails, avec sous le lien une carte ouverte intitulée L’équipe Wails et une courte description](/assets/fluidui/reference/hover-card-light.webp?theme=light)
---
[Notification temporaire](/experimental/fluidui/reference/components/toast/)
![Une fenêtre avec les boutons Enregistrer et Échouer et, dans son coin inférieur droit, deux cartes de notification : Modifications enregistrées avec les boutons Annuler et Ignorer, et une carte rouge Échec de l’enregistrement](/assets/fluidui/reference/toast-dark.webp?theme=dark)
![Une fenêtre avec les boutons Enregistrer et Échouer et, dans son coin inférieur droit, deux cartes de notification : Modifications enregistrées avec les boutons Annuler et Ignorer, et une carte rouge Échec de l’enregistrement](/assets/fluidui/reference/toast-light.webp?theme=light)
---
[Menu déroulant](/experimental/fluidui/reference/components/dropdown-menu/)
![Un menu ouvert sous un bouton Mon compte, contenant Profil avec un raccourci, Facturation, un séparateur, Vue compacte cochée et Aide avec une flèche de sous-menu](/assets/fluidui/reference/dropdown-menu-dark.webp?theme=dark)
![Un menu ouvert sous un bouton Mon compte, contenant Profil avec un raccourci, Facturation, un séparateur, Vue compacte cochée et Aide avec une flèche de sous-menu](/assets/fluidui/reference/dropdown-menu-light.webp?theme=light)
---
[Menu contextuel](/experimental/fluidui/reference/components/context-menu/)
![Une ligne de fichier nommée Quarterly report.pdf avec, à côté, un menu ouvert contenant Ouvrir, Renommer, un séparateur et Déplacer vers la corbeille en rouge](/assets/fluidui/reference/context-menu-dark.webp?theme=dark)
![Une ligne de fichier nommée Quarterly report.pdf avec, à côté, un menu ouvert contenant Ouvrir, Renommer, un séparateur et Déplacer vers la corbeille en rouge](/assets/fluidui/reference/context-menu-light.webp?theme=light)
---
[Commande](/experimental/fluidui/reference/components/command/)
![Une palette de commandes avec un champ de recherche affichant Saisissez une commande ou effectuez une recherche, et deux groupes d’actions, Fichier et Affichage, chaque action étant accompagnée de son raccourci clavier](/assets/fluidui/reference/command-dark.webp?theme=dark)
![Une palette de commandes avec un champ de recherche affichant Saisissez une commande ou effectuez une recherche, et deux groupes d’actions, Fichier et Affichage, chaque action étant accompagnée de son raccourci clavier](/assets/fluidui/reference/command-light.webp?theme=light)
---
[Barre de menus](/experimental/fluidui/reference/components/menubar/)
![Une ligne affichant Dernière action : aucune au-dessus d’une barre de menus contenant Fichier, Édition et Affichage, avec le menu Fichier ouvert en dessous et contenant Nouvelle fenêtre, Ouvrir, un séparateur et Quitter, chacun accompagné d’un raccourci](/assets/fluidui/reference/menubar-dark.webp?theme=dark)
![Une ligne affichant Dernière action : aucune au-dessus d’une barre de menus contenant Fichier, Édition et Affichage, avec le menu Fichier ouvert en dessous et contenant Nouvelle fenêtre, Ouvrir, un séparateur et Quitter, chacun accompagné d’un raccourci](/assets/fluidui/reference/menubar-light.webp?theme=light)
@end

## Navigation

@cards{cols="3"}
[Onglets](/experimental/fluidui/reference/components/tabs/)
![Une rangée de trois onglets, Compte, Mot de passe et Facturation estompé, avec l’onglet Compte sélectionné et sa carte contenant un champ de nom d’affichage en dessous](/assets/fluidui/reference/tabs-dark.webp?theme=dark)
![Une rangée de trois onglets, Compte, Mot de passe et Facturation estompé, avec l’onglet Compte sélectionné et sa carte contenant un champ de nom d’affichage en dessous](/assets/fluidui/reference/tabs-light.webp?theme=light)
---
[Accordéon](/experimental/fluidui/reference/components/accordion/)
![Une liste de trois questions avec des chevrons de dépliage ; la première, sur l’expédition, est ouverte et affiche sa réponse, tandis que les deux autres sont fermées](/assets/fluidui/reference/accordion-dark.webp?theme=dark)
![Une liste de trois questions avec des chevrons de dépliage ; la première, sur l’expédition, est ouverte et affiche sa réponse, tandis que les deux autres sont fermées](/assets/fluidui/reference/accordion-light.webp?theme=light)
---
[Section repliable](/experimental/fluidui/reference/components/collapsible/)
![Un bouton avec contour intitulé Afficher les fichiers modifiés et doté d’une icône de dépliage, avec en dessous une liste ouverte de trois noms de fichiers](/assets/fluidui/reference/collapsible-dark.webp?theme=dark)
![Un bouton avec contour intitulé Afficher les fichiers modifiés et doté d’une icône de dépliage, avec en dessous une liste ouverte de trois noms de fichiers](/assets/fluidui/reference/collapsible-light.webp?theme=light)
---
[Fil d’Ariane](/experimental/fluidui/reference/components/breadcrumb/)
![Un fil d’Ariane affichant Accueil, Composants et Fil d’Ariane, séparés par des chevrons, le dernier élément étant en caractères gras, au-dessus d’une ligne invitant à cliquer sur un élément du fil](/assets/fluidui/reference/breadcrumb-dark.webp?theme=dark)
![Un fil d’Ariane affichant Accueil, Composants et Fil d’Ariane, séparés par des chevrons, le dernier élément étant en caractères gras, au-dessus d’une ligne invitant à cliquer sur un élément du fil](/assets/fluidui/reference/breadcrumb-light.webp?theme=light)
---
[Barre de chemin](/experimental/fluidui/reference/components/path-bar/)
![Un chemin de cinq étapes, Accueil, Projets, website, assets et images, séparées par des chevrons, la dernière étape étant mise en évidence, au-dessus d’une ligne invitant à cliquer sur un dossier](/assets/fluidui/reference/path-bar-dark.webp?theme=dark)
![Un chemin de cinq étapes, Accueil, Projets, website, assets et images, séparées par des chevrons, la dernière étape étant mise en évidence, au-dessus d’une ligne invitant à cliquer sur un dossier](/assets/fluidui/reference/path-bar-light.webp?theme=light)
---
[Pagination](/experimental/fluidui/reference/components/pagination/)
![Une rangée de numéros de page de 1 à 12, la page 4 étant entourée d’un contour pour indiquer qu’il s’agit de la page actuelle, au-dessus d’une ligne affichant Page 4 sur 12](/assets/fluidui/reference/pagination-dark.webp?theme=dark)
![Une rangée de numéros de page de 1 à 12, la page 4 étant entourée d’un contour pour indiquer qu’il s’agit de la page actuelle, au-dessus d’une ligne affichant Page 4 sur 12](/assets/fluidui/reference/pagination-light.webp?theme=light)
---
[Menu de navigation](/experimental/fluidui/reference/components/navigation-menu/)
![Une barre de menus contenant Guides, Composants et Journal des modifications ; la fenêtre contextuelle Guides est ouverte en dessous, avec l’en-tête Découvrir la boîte à outils et deux boutons fantômes, Installation et Première application](/assets/fluidui/reference/navigation-menu-dark.webp?theme=dark)
![Une barre de menus contenant Guides, Composants et Journal des modifications ; la fenêtre contextuelle Guides est ouverte en dessous, avec l’en-tête Découvrir la boîte à outils et deux boutons fantômes, Installation et Première application](/assets/fluidui/reference/navigation-menu-light.webp?theme=light)
---
[Barre latérale](/experimental/fluidui/reference/components/sidebar/)
![Une grande barre latérale intitulée Acme répertoriant Boîte de réception, Projets, Calendrier et Paramètres, avec Boîte de réception active et un pied de page indiquant Connecté en tant qu’Alex, à côté d’une ligne de texte invitant à choisir une destination](/assets/fluidui/reference/sidebar-dark.webp?theme=dark)
![Une grande barre latérale intitulée Acme répertoriant Boîte de réception, Projets, Calendrier et Paramètres, avec Boîte de réception active et un pied de page indiquant Connecté en tant qu’Alex, à côté d’une ligne de texte invitant à choisir une destination](/assets/fluidui/reference/sidebar-light.webp?theme=light)
---
[Liste de sources](/experimental/fluidui/reference/components/source-list/)
![Une barre latérale teintée comprenant une section Favoris avec Récents, Documents et Téléchargements, ainsi qu’une section Emplacements avec Macintosh HD et Cloud, Récents étant sélectionné, à côté du nom de la sélection](/assets/fluidui/reference/source-list-dark.webp?theme=dark)
![Une barre latérale teintée comprenant une section Favoris avec Récents, Documents et Téléchargements, ainsi qu’une section Emplacements avec Macintosh HD et Cloud, Récents étant sélectionné, à côté du nom de la sélection](/assets/fluidui/reference/source-list-light.webp?theme=light)
---
[Carrousel](/experimental/fluidui/reference/components/carousel/)
![Une carte intitulée Montagnes, Photo 1 sur 4, dans un carrousel, avec de part et d’autre un bouton rond à flèche permettant de passer à l’élément précédent ou suivant](/assets/fluidui/reference/carousel-dark.webp?theme=dark)
![Une carte intitulée Montagnes, Photo 1 sur 4, dans un carrousel, avec de part et d’autre un bouton rond à flèche permettant de passer à l’élément précédent ou suivant](/assets/fluidui/reference/carousel-light.webp?theme=light)
---
[Pile de cartes](/experimental/fluidui/reference/components/card-stack/)
![Une carte intitulée Créer un compte, Étape 1 sur 3, derrière laquelle apparaissent les bords de deux autres cartes, avec un compteur 1 / 3 et des flèches Précédent et Suivant en bas à droite](/assets/fluidui/reference/card-stack-dark.webp?theme=dark)
![Une carte intitulée Créer un compte, Étape 1 sur 3, derrière laquelle apparaissent les bords de deux autres cartes, avec un compteur 1 / 3 et des flèches Précédent et Suivant en bas à droite](/assets/fluidui/reference/card-stack-light.webp?theme=light)
@end

## Mise en page

@cards{cols="3"}
[Disposition flexible](/experimental/fluidui/reference/components/flex/)
![Une carte de version comprenant une ligne avec le titre Version 2.4 et les boutons Partager et Publier à droite, une ligne d’étiquettes réparties sur plusieurs lignes, un séparateur, puis un pied de page avec une date à gauche et une taille à droite](/assets/fluidui/reference/flex-dark.webp?theme=dark)
![Une carte de version comprenant une ligne avec le titre Version 2.4 et les boutons Partager et Publier à droite, une ligne d’étiquettes réparties sur plusieurs lignes, un séparateur, puis un pied de page avec une date à gauche et une taille à droite](/assets/fluidui/reference/flex-light.webp?theme=light)
---
[Grille](/experimental/fluidui/reference/components/grid/)
![Trois cartes identiques sur une ligne, Visiteurs, Commandes et Chiffre d’affaires, chacune affichant un grand nombre, puis une quatrième carte, Résumé, contenant une ligne de texte et occupant toute la largeur en dessous](/assets/fluidui/reference/grid-dark.webp?theme=dark)
![Trois cartes identiques sur une ligne, Visiteurs, Commandes et Chiffre d’affaires, chacune affichant un grand nombre, puis une quatrième carte, Résumé, contenant une ligne de texte et occupant toute la largeur en dessous](/assets/fluidui/reference/grid-light.webp?theme=light)
---
[Zone de défilement](/experimental/fluidui/reference/components/scroll-area/)
![Un cadre affichant une liste de versions à partir de 2.30.0, tronquée en bas du cadre et dotée d’une barre de défilement, au-dessus d’une ligne invitant à faire défiler la liste](/assets/fluidui/reference/scroll-area-dark.webp?theme=dark)
![Un cadre affichant une liste de versions à partir de 2.30.0, tronquée en bas du cadre et dotée d’une barre de défilement, au-dessus d’une ligne invitant à faire défiler la liste](/assets/fluidui/reference/scroll-area-light.webp?theme=light)
---
[Redimensionnable](/experimental/fluidui/reference/components/resizable/)
![Deux cartes côte à côte, Dossiers à gauche et Message à droite, séparées par une barre dotée d’une poignée](/assets/fluidui/reference/resizable-dark.webp?theme=dark)
![Deux cartes côte à côte, Dossiers à gauche et Message à droite, séparées par une barre dotée d’une poignée](/assets/fluidui/reference/resizable-light.webp?theme=light)
---
[Espace de travail ancrable](/experimental/fluidui/reference/components/dock-workspace/)
![Un espace de travail comprenant un groupe d’onglets Fichiers à gauche, un groupe d’éditeurs main.go et notes.md en haut à droite et un groupe Console en dessous, chacun doté d’une barre d’onglets](/assets/fluidui/reference/dock-workspace-dark.webp?theme=dark)
![Un espace de travail comprenant un groupe d’onglets Fichiers à gauche, un groupe d’éditeurs main.go et notes.md en haut à droite et un groupe Console en dessous, chacun doté d’une barre d’onglets](/assets/fluidui/reference/dock-workspace-light.webp?theme=light)
---
[Direction](/experimental/fluidui/reference/components/direction/)
![Un formulaire de droite à gauche comprenant à droite un libellé arabe pour le nom d’utilisateur, un champ de texte avec un texte indicatif en arabe, puis deux boutons, Enregistrer et Annuler en arabe, alignés à partir du bord droit](/assets/fluidui/reference/direction-dark.webp?theme=dark)
![Un formulaire de droite à gauche comprenant à droite un libellé arabe pour le nom d’utilisateur, un champ de texte avec un texte indicatif en arabe, puis deux boutons, Enregistrer et Annuler en arabe, alignés à partir du bord droit](/assets/fluidui/reference/direction-light.webp?theme=light)
---
[Panoramique et zoom](/experimental/fluidui/reference/components/pan-zoom/)
![Un canevas à points contenant une carte intitulée Affiche de lancement, avec une ligne de texte invitant à faire défiler pour zoomer et à faire glisser l’arrière-plan pour effectuer un panoramique](/assets/fluidui/reference/pan-zoom-dark.webp?theme=dark)
![Un canevas à points contenant une carte intitulée Affiche de lancement, avec une ligne de texte invitant à faire défiler pour zoomer et à faire glisser l’arrière-plan pour effectuer un panoramique](/assets/fluidui/reference/pan-zoom-light.webp?theme=light)
@end

## Données

@cards{cols="3"}
[Grille de données](/experimental/fluidui/reference/components/data-grid/)
![Une grille de données de fichiers avec les colonnes Nom, Type, Taille et Modification, un en-tête doté de commandes de tri et de redimensionnement, puis un pied de page affichant le nombre de lignes, la taille de page et les commandes de pagination](/assets/fluidui/reference/data-grid-dark.webp?theme=dark)
![Une grille de données de fichiers avec les colonnes Nom, Type, Taille et Modification, un en-tête doté de commandes de tri et de redimensionnement, puis un pied de page affichant le nombre de lignes, la taille de page et les commandes de pagination](/assets/fluidui/reference/data-grid-light.webp?theme=light)
---
[Tableau](/experimental/fluidui/reference/components/table/)
![Un tableau de quatre factures avec les colonnes Facture, Client, Statut et Montant, les montants étant alignés à droite](/assets/fluidui/reference/table-dark.webp?theme=dark)
![Un tableau de quatre factures avec les colonnes Facture, Client, Statut et Montant, les montants étant alignés à droite](/assets/fluidui/reference/table-light.webp?theme=light)
---
[Tableau de données](/experimental/fluidui/reference/components/data-table/)
![Un tableau de données de factures comprenant un champ de recherche, un bouton Colonnes, des en-têtes de colonne pouvant être triés, une case à cocher sur chaque ligne, puis un pied de page avec les commandes de pagination et le nombre d’éléments sélectionnés](/assets/fluidui/reference/data-table-dark.webp?theme=dark)
![Un tableau de données de factures comprenant un champ de recherche, un bouton Colonnes, des en-têtes de colonne pouvant être triés, une case à cocher sur chaque ligne, puis un pied de page avec les commandes de pagination et le nombre d’éléments sélectionnés](/assets/fluidui/reference/data-table-light.webp?theme=light)
---
[Vue arborescente](/experimental/fluidui/reference/components/tree-view/)
![L’arborescence d’un projet Go dans laquelle les dossiers cmd et internal sont ouverts, avec des icônes de fichiers, la taille de chaque fichier après son nom et le fichier server sélectionné](/assets/fluidui/reference/tree-view-dark.webp?theme=dark)
![L’arborescence d’un projet Go dans laquelle les dossiers cmd et internal sont ouverts, avec des icônes de fichiers, la taille de chaque fichier après son nom et le fichier server sélectionné](/assets/fluidui/reference/tree-view-light.webp?theme=light)
---
[Liste virtuelle](/experimental/fluidui/reference/components/virtual-list/)
![Une liste déroulante de lignes de journal numérotées en police à chasse fixe, avec une ligne en dessous indiquant laquelle est sélectionnée](/assets/fluidui/reference/virtual-list-dark.webp?theme=dark)
![Une liste déroulante de lignes de journal numérotées en police à chasse fixe, avec une ligne en dessous indiquant laquelle est sélectionnée](/assets/fluidui/reference/virtual-list-light.webp?theme=light)
---
[Grille virtuelle](/experimental/fluidui/reference/components/virtual-grid/)
![Une grille de cartes de photos, chacune comprenant un aperçu coloré et un nom de fichier, avec une carte sélectionnée et une ligne en dessous indiquant laquelle](/assets/fluidui/reference/virtual-grid-dark.webp?theme=dark)
![Une grille de cartes de photos, chacune comprenant un aperçu coloré et un nom de fichier, avec une carte sélectionnée et une ligne en dessous indiquant laquelle](/assets/fluidui/reference/virtual-grid-light.webp?theme=light)
---
[Graphique](/experimental/fluidui/reference/components/chart/)
![Un histogramme des visites mensuelles sur six mois, avec pour chaque mois une barre Web bleue et une seconde barre Mobile, une légende et une ligne en dessous](/assets/fluidui/reference/chart-dark.webp?theme=dark)
![Un histogramme des visites mensuelles sur six mois, avec pour chaque mois une barre Web bleue et une seconde barre Mobile, une légende et une ligne en dessous](/assets/fluidui/reference/chart-light.webp?theme=light)
---
[Nid d’abeilles](/experimental/fluidui/reference/components/honeycomb/)
![Une grille titrée de tuiles hexagonales, une par ville, indiquant chacune son nombre de commandes et colorée du violet clair au violet profond en fonction de ce nombre, avec une légende allant de 18 à 95 en dessous](/assets/fluidui/reference/honeycomb-dark.webp?theme=dark)
![Une grille titrée de tuiles hexagonales, une par ville, indiquant chacune son nombre de commandes et colorée du violet clair au violet profond en fonction de ce nombre, avec une légende allant de 18 à 95 en dessous](/assets/fluidui/reference/honeycomb-light.webp?theme=light)
---
[Liste de l’inspecteur](/experimental/fluidui/reference/components/inspector-list/)
![Une liste de déclarations CSS pour button.primary, chacune comprenant une case à cocher, un nom, une valeur et une ligne source, avec une couleur accompagnée d’un échantillon bleu et une déclaration barrée](/assets/fluidui/reference/inspector-list-dark.webp?theme=dark)
![Une liste de déclarations CSS pour button.primary, chacune comprenant une case à cocher, un nom, une valeur et une ligne source, avec une couleur accompagnée d’un échantillon bleu et une déclaration barrée](/assets/fluidui/reference/inspector-list-light.webp?theme=light)
---
[Vue en plan](/experimental/fluidui/reference/components/outline-view/)
![Le plan d’un document HTML dans lequel html, body et main sont ouverts, chaque élément étant représenté sous forme de balise, avec une ligne en dessous indiquant l’élément sélectionné](/assets/fluidui/reference/outline-view-dark.webp?theme=dark)
![Le plan d’un document HTML dans lequel html, body et main sont ouverts, chaque élément étant représenté sous forme de balise, avec une ligne en dessous indiquant l’élément sélectionné](/assets/fluidui/reference/outline-view-light.webp?theme=light)
---
[Modèle de boîte](/experimental/fluidui/reference/components/box-model/)
![Des boîtes imbriquées intitulées marge, bordure et remplissage autour d’une boîte de contenu de 320 sur 96](/assets/fluidui/reference/box-model-dark.webp?theme=dark)
![Des boîtes imbriquées intitulées marge, bordure et remplissage autour d’une boîte de contenu de 320 sur 96](/assets/fluidui/reference/box-model-light.webp?theme=light)
---
[Grille de pixels](/experimental/fluidui/reference/components/pixel-grid/)
![Une grille de cellules dans laquelle les cellules rouges forment un cœur, avec une ligne en dessous indiquant la ligne et la colonne survolées par le pointeur](/assets/fluidui/reference/pixel-grid-dark.webp?theme=dark)
![Une grille de cellules dans laquelle les cellules rouges forment un cœur, avec une ligne en dessous indiquant la ligne et la colonne survolées par le pointeur](/assets/fluidui/reference/pixel-grid-light.webp?theme=light)
---
[Graphe de forces](/experimental/fluidui/reference/components/force-graph/)
![Un graphe de sept packages Go représentés par des cercles colorés reliés par des lignes, avec le package server sélectionné et une ligne en dessous indiquant son nom](/assets/fluidui/reference/force-graph-dark.webp?theme=dark)
![Un graphe de sept packages Go représentés par des cercles colorés reliés par des lignes, avec le package server sélectionné et une ligne en dessous indiquant son nom](/assets/fluidui/reference/force-graph-light.webp?theme=light)
---
[Flux](/experimental/fluidui/reference/components/flow/)
![Un canevas de flux de travail sur fond pointillé, avec un nœud Webhook relié aux nœuds Validate et Save, eux-mêmes reliés à un nœud Notify, ainsi que des flèches et un libellé sur une même ligne](/assets/fluidui/reference/flow-dark.webp?theme=dark)
![Un canevas de flux de travail sur fond pointillé, avec un nœud Webhook relié aux nœuds Validate et Save, eux-mêmes reliés à un nœud Notify, ainsi que des flèches et un libellé sur une même ligne](/assets/fluidui/reference/flow-light.webp?theme=light)
@end

## Documents

@cards{cols="3"}
[Vue Markdown](/experimental/fluidui/reference/components/markdown-view/)
![Un document Markdown comportant un titre Getting started, un lien, un tableau de commandes à deux colonnes, un bloc de code Go et, en dessous, une ligne pour le dernier lien](/assets/fluidui/reference/markdown-view-dark.webp?theme=dark)
![Un document Markdown comportant un titre Getting started, un lien, un tableau de commandes à deux colonnes, un bloc de code Go et, en dessous, une ligne pour le dernier lien](/assets/fluidui/reference/markdown-view-light.webp?theme=light)
---
[Vue texte](/experimental/fluidui/reference/components/text-view/)
![Un fichier source Go avec des numéros de ligne et une coloration syntaxique des mots-clés, des chaînes et des appels de fonction](/assets/fluidui/reference/text-view-dark.webp?theme=dark)
![Un fichier source Go avec des numéros de ligne et une coloration syntaxique des mots-clés, des chaînes et des appels de fonction](/assets/fluidui/reference/text-view-light.webp?theme=light)
---
[Éditeur de texte enrichi](/experimental/fluidui/reference/components/rich-text-editor/)
![Un éditeur contenant des notes de version avec un titre, un paragraphe comportant des mots en gras et en italique, une liste à puces et, en dessous, un nombre de caractères](/assets/fluidui/reference/rich-text-editor-dark.webp?theme=dark)
![Un éditeur contenant des notes de version avec un titre, un paragraphe comportant des mots en gras et en italique, une liste à puces et, en dessous, un nombre de caractères](/assets/fluidui/reference/rich-text-editor-light.webp?theme=light)
---
[Vue des différences](/experimental/fluidui/reference/components/diff-view/)
![Les différences unifiées d’une fonction Go, avec une ligne supprimée en rouge et deux lignes ajoutées en vert, ainsi que les numéros de ligne à gauche](/assets/fluidui/reference/diff-view-dark.webp?theme=dark)
![Les différences unifiées d’une fonction Go, avec une ligne supprimée en rouge et deux lignes ajoutées en vert, ainsi que les numéros de ligne à gauche](/assets/fluidui/reference/diff-view-light.webp?theme=light)
---
[Terminal](/experimental/fluidui/reference/components/terminal/)
![Un bouton Run tests au-dessus d’un terminal affichant une invite verte, la commande go test, une ligne indiquant la réussite d’un package, une autre avec FAIL en rouge, puis une nouvelle invite](/assets/fluidui/reference/terminal-dark.webp?theme=dark)
![Un bouton Run tests au-dessus d’un terminal affichant une invite verte, la commande go test, une ligne indiquant la réussite d’un package, une autre avec FAIL en rouge, puis une nouvelle invite](/assets/fluidui/reference/terminal-light.webp?theme=light)
@end

## Médias

@cards{cols="3"}
[Carte](/experimental/fluidui/reference/components/map/)
![Une carte de l’Europe occidentale avec trois marqueurs, Londres, Paris et Berlin, des boutons de zoom dans un coin et une ligne d’attribution en bas, au-dessus d’une ligne invitant le lecteur à faire glisser la carte, à la faire défiler et à cliquer sur un marqueur](/assets/fluidui/reference/map-dark.webp?theme=dark)
![Une carte de l’Europe occidentale avec trois marqueurs, Londres, Paris et Berlin, des boutons de zoom dans un coin et une ligne d’attribution en bas, au-dessus d’une ligne invitant le lecteur à faire glisser la carte, à la faire défiler et à cliquer sur un marqueur](/assets/fluidui/reference/map-light.webp?theme=light)
---
[Visionneuse PDF](/experimental/fluidui/reference/components/pdf-viewer/)
![Une visionneuse PDF avec une barre d’outils comprenant des flèches de navigation entre les pages, un champ de numéro de page et des boutons de zoom, une colonne de miniatures de pages à gauche et, à côté, la couverture de la brochure This is Wales représentant une ville portuaire aux maisons colorées sous le clocher d’une église](/assets/fluidui/reference/pdf-viewer-dark.webp?theme=dark)
![Une visionneuse PDF avec une barre d’outils comprenant des flèches de navigation entre les pages, un champ de numéro de page et des boutons de zoom, une colonne de miniatures de pages à gauche et, à côté, la couverture de la brochure This is Wales représentant une ville portuaire aux maisons colorées sous le clocher d’une église](/assets/fluidui/reference/pdf-viewer-light.webp?theme=light)
---
[Comparaison d’images](/experimental/fluidui/reference/components/image-comparison/)
![Un paysage représenté deux fois, dans des couleurs froides à gauche d’un séparateur vertical et dans des couleurs chaudes à droite, avec les libellés Original et Graded dans les coins et une poignée ronde sur le séparateur](/assets/fluidui/reference/image-comparison-dark.webp?theme=dark)
![Un paysage représenté deux fois, dans des couleurs froides à gauche d’un séparateur vertical et dans des couleurs chaudes à droite, avec les libellés Original et Graded dans les coins et une poignée ronde sur le séparateur](/assets/fluidui/reference/image-comparison-light.webp?theme=light)
---
[Vidéo](/experimental/fluidui/reference/components/video/)
![Le clip vidéo Lion de Casi en cours de lecture, avec une rangée de commandes en dessous : pause, barre de progression, temps, sourdine, volume et plein écran](/assets/fluidui/reference/video-dark.webp?theme=dark)
![Le clip vidéo Lion de Casi en cours de lecture, avec une rangée de commandes en dessous : pause, barre de progression, temps, sourdine, volume et plein écran](/assets/fluidui/reference/video-light.webp?theme=light)
@end

## Conversation

@cards{cols="3"}
[Conversation](/experimental/fluidui/reference/components/conversation/)
![Une conversation entre un utilisateur et un assistant : deux messages de l’utilisateur et une réponse de l’assistant avec une ligne Read config.go marquée comme terminée et une ligne Run go test marquée comme en cours d’exécution](/assets/fluidui/reference/conversation-dark.webp?theme=dark)
![Une conversation entre un utilisateur et un assistant : deux messages de l’utilisateur et une réponse de l’assistant avec une ligne Read config.go marquée comme terminée et une ligne Run go test marquée comme en cours d’exécution](/assets/fluidui/reference/conversation-light.webp?theme=light)
---
[Défilement des messages](/experimental/fluidui/reference/components/message-scroller/)
![Un historique défilant avec un marqueur Today suivi de messages alternés d’un utilisateur et du système d’intégration continue, ainsi qu’une barre de défilement à droite](/assets/fluidui/reference/message-scroller-dark.webp?theme=dark)
![Un historique défilant avec un marqueur Today suivi de messages alternés d’un utilisateur et du système d’intégration continue, ainsi qu’une barre de défilement à droite](/assets/fluidui/reference/message-scroller-light.webp?theme=light)
---
[Message](/experimental/fluidui/reference/components/message/)
![Trois messages : un message de l’utilisateur à droite, un message de Riley à gauche avec le statut Seen et les actions Reply et Copy, et une notification système indiquant que Riley a rejoint la conversation](/assets/fluidui/reference/message-dark.webp?theme=dark)
![Trois messages : un message de l’utilisateur à droite, un message de Riley à gauche avec le statut Seen et les actions Reply et Copy, et une notification système indiquant que Riley a rejoint la conversation](/assets/fluidui/reference/message-light.webp?theme=light)
---
[Bulle](/experimental/fluidui/reference/components/bubble/)
![Une bulle reçue indiquant Lunch at noon et, à droite, une bulle envoyée avec une réaction Like affichant le nombre 2](/assets/fluidui/reference/bubble-dark.webp?theme=dark)
![Une bulle reçue indiquant Lunch at noon et, à droite, une bulle envoyée avec une réaction Like affichant le nombre 2](/assets/fluidui/reference/bubble-light.webp?theme=light)
---
[Zone de rédaction](/experimental/fluidui/reference/components/composer/)
![Une zone de message avec le texte indicatif Write a reply, une indication concernant Enter et Shift+Enter et un bouton Send, ainsi qu’une ligne d’état en dessous](/assets/fluidui/reference/composer-dark.webp?theme=dark)
![Une zone de message avec le texte indicatif Write a reply, une indication concernant Enter et Shift+Enter et un bouton Send, ainsi qu’une ligne d’état en dessous](/assets/fluidui/reference/composer-light.webp?theme=light)
---
[Saisie d’invite](/experimental/fluidui/reference/components/prompt-input/)
![Une zone d’invite multiligne avec le texte indicatif Ask the assistant to change something, une indication en bas et un bouton Send, ainsi qu’une ligne d’état en dessous](/assets/fluidui/reference/prompt-input-dark.webp?theme=dark)
![Une zone d’invite multiligne avec le texte indicatif Ask the assistant to change something, une indication en bas et un bouton Send, ainsi qu’une ligne d’état en dessous](/assets/fluidui/reference/prompt-input-light.webp?theme=light)
---
[Pièce jointe](/experimental/fluidui/reference/components/attachment/)
![Trois étiquettes de fichier : report.pdf terminé avec un bouton de suppression, design-assets.zip en cours de téléversement à 60 % et contract.docx en état d’erreur](/assets/fluidui/reference/attachment-dark.webp?theme=dark)
![Trois étiquettes de fichier : report.pdf terminé avec un bouton de suppression, design-assets.zip en cours de téléversement à 60 % et contract.docx en état d’erreur](/assets/fluidui/reference/attachment-light.webp?theme=light)
---
[Marqueur](/experimental/fluidui/reference/components/marker/)
![Un marqueur Today au-dessus d’un message et, en dessous, un marqueur Unread messages accompagné d’une note indiquant que la nouvelle activité commence ici](/assets/fluidui/reference/marker-dark.webp?theme=dark)
![Un marqueur Today au-dessus d’un message et, en dessous, un marqueur Unread messages accompagné d’une note indiquant que la nouvelle activité commence ici](/assets/fluidui/reference/marker-light.webp?theme=light)
---
[Raisonnement](/experimental/fluidui/reference/components/reasoning/)
![Deux lignes de raisonnement : une ligne Thought ouverte contenant deux paragraphes Markdown et une ligne Thinking toujours en cours d’exécution](/assets/fluidui/reference/reasoning-dark.webp?theme=dark)
![Deux lignes de raisonnement : une ligne Thought ouverte contenant deux paragraphes Markdown et une ligne Thinking toujours en cours d’exécution](/assets/fluidui/reference/reasoning-light.webp?theme=light)
---
[Appel d’outil](/experimental/fluidui/reference/components/tool-call/)
![Quatre lignes d’appel d’outil : une lecture terminée, une modification ouverte avec un diff en couleur, une commande Bash en cours d’exécution et une commande Bash ayant échoué](/assets/fluidui/reference/tool-call-dark.webp?theme=dark)
![Quatre lignes d’appel d’outil : une lecture terminée, une modification ouverte avec un diff en couleur, une commande Bash en cours d’exécution et une commande Bash ayant échoué](/assets/fluidui/reference/tool-call-light.webp?theme=light)
---
[Groupe de travail](/experimental/fluidui/reference/components/work-group/)
![Un groupe de travail replié indiquant 2 commandes exécutées et 2 fichiers lus, au-dessus d’un groupe ouvert en cours d’exécution qui affiche une lecture terminée et un go test en cours d’exécution](/assets/fluidui/reference/work-group-dark.webp?theme=dark)
![Un groupe de travail replié indiquant 2 commandes exécutées et 2 fichiers lus, au-dessus d’un groupe ouvert en cours d’exécution qui affiche une lecture terminée et un go test en cours d’exécution](/assets/fluidui/reference/work-group-light.webp?theme=light)
---
[Liste des tâches](/experimental/fluidui/reference/components/task-list/)
![Une liste de quatre étapes : la première cochée, la deuxième indiquée comme étant en cours d’exécution et les deux autres en attente](/assets/fluidui/reference/task-list-dark.webp?theme=dark)
![Une liste de quatre étapes : la première cochée, la deuxième indiquée comme étant en cours d’exécution et les deux autres en attente](/assets/fluidui/reference/task-list-light.webp?theme=light)
---
[Carte de plan](/experimental/fluidui/reference/components/plan-card/)
![Une carte de plan avec un titre, trois étapes numérotées, un bouton de menu dans l’en-tête, les boutons Continuer la planification et Mettre en œuvre le plan, ainsi qu’une ligne d’état en dessous](/assets/fluidui/reference/plan-card-dark.webp?theme=dark)
![Une carte de plan avec un titre, trois étapes numérotées, un bouton de menu dans l’en-tête, les boutons Continuer la planification et Mettre en œuvre le plan, ainsi qu’une ligne d’état en dessous](/assets/fluidui/reference/plan-card-light.webp?theme=light)
---
[Demande d’approbation](/experimental/fluidui/reference/components/approval-request/)
![Une carte d’approbation pour une commande, affichant la commande go test en chasse fixe, le motif, une ligne En attente d’approbation avec les boutons Refuser et Approuver et un menu Plus, ainsi qu’une ligne d’état en dessous](/assets/fluidui/reference/approval-request-dark.webp?theme=dark)
![Une carte d’approbation pour une commande, affichant la commande go test en chasse fixe, le motif, une ligne En attente d’approbation avec les boutons Refuser et Approuver et un menu Plus, ainsi qu’une ligne d’état en dessous](/assets/fluidui/reference/approval-request-light.webp?theme=light)
---
[Questionnaire](/experimental/fluidui/reference/components/questionnaire/)
![Un questionnaire affichant sa première question, Choisissez votre espace de travail, avec les choix Personnel et Équipe, une barre de progression, les boutons Retour et Continuer, ainsi qu’une ligne d’état en dessous](/assets/fluidui/reference/questionnaire-dark.webp?theme=dark)
![Un questionnaire affichant sa première question, Choisissez votre espace de travail, avec les choix Personnel et Équipe, une barre de progression, les boutons Retour et Continuer, ainsi qu’une ligne d’état en dessous](/assets/fluidui/reference/questionnaire-light.webp?theme=light)
@end
