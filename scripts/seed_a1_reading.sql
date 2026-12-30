INSERT INTO questions (exam_id, module, position, prompt_text, passage_text, options, correct_option, points, cefr_level)
VALUES
(
  '22222222-2222-2222-2222-222222222222', 'READING', 101,
  'Quel jour la boulangerie est-elle fermée ?',
  'Boulangerie Saint-Laurent : Ouvert du mardi au dimanche de 7h00 à 19h00. Fermé le lundi.',
  '["Le lundi", "Le mardi", "Le samedi", "Le dimanche"]'::jsonb,
  0, 1, 'A1'
),
(
  '22222222-2222-2222-2222-222222222222', 'READING', 102,
  'Combien coûte un café et un croissant ?',
  'Café du Coin — Formule matin : 1 café + 1 croissant = 4,50 $. Valable jusqu’à 11h00.',
  '["3,50 $", "4,50 $", "5,00 $", "11,00 $"]'::jsonb,
  1, 1, 'A1'
),
(
  '22222222-2222-2222-2222-222222222222', 'READING', 103,
  'Que doit faire le visiteur ?',
  'Bienvenue ! Veuillez sonner et attendre la réception avant d’entrer.',
  '["Partir tout de suite", "Ouvrir la porte sans attendre", "Sonner et attendre", "Téléphoner au directeur"]'::jsonb,
  2, 1, 'A1'
),
(
  '22222222-2222-2222-2222-222222222222', 'READING', 104,
  'À quelle heure commence le film ?',
  'Cinéma Central : Séance de 18h30 — "Le Voyage". Ouverture des portes à 18h00.',
  '["À 18h00", "À 18h15", "À 18h30", "À 19h00"]'::jsonb,
  2, 1, 'A1'
),
(
  '22222222-2222-2222-2222-222222222222', 'READING', 105,
  'Qui écrit ce message ?',
  'Salut Marc, je suis devant la gare. J’ai un manteau rouge. À tout de suite ! Sophie',
  '["Marc", "Sophie", "Le chauffeur", "Le vendeur"]'::jsonb,
  1, 1, 'A1'
),
(
  '22222222-2222-2222-2222-222222222222', 'READING', 106,
  'Qu’est-ce qui est interdit ici ?',
  'Parc Municipal : Merci de tenir votre chien en laisse. Interdit de faire du vélo sur la pelouse.',
  '["Marcher dans le parc", "Promener un chien", "Faire du vélo sur la pelouse", "S’asseoir sur un banc"]'::jsonb,
  2, 1, 'A1'
),
(
  '22222222-2222-2222-2222-222222222222', 'READING', 107,
  'Quel est le prix de la livraison ?',
  'Librairie du Nord : Livraison gratuite pour toute commande de plus de 30 $. Sinon : 5 $.',
  '["Gratuite dès 30 $", "Toujours 5 $", "Toujours gratuite", "30 $"]'::jsonb,
  0, 1, 'A1'
),
(
  '22222222-2222-2222-2222-222222222222', 'READING', 108,
  'Quand le cours de français a-t-il lieu ?',
  'Centre Communautaire : Cours de français débutant (A1) chaque mercredi de 18h à 20h, salle 204.',
  '["Le lundi matin", "Le mardi soir", "Le mercredi soir", "Le vendredi après-midi"]'::jsonb,
  2, 1, 'A1'
),
(
  '22222222-2222-2222-2222-222222222222', 'READING', 109,
  'Où se trouve l’ascenseur ?',
  'Hôtel Étoile : L’ascenseur est au fond du couloir, à droite des escaliers.',
  '["À l’entrée", "Au fond du couloir à droite", "Au premier étage", "Dehors"]'::jsonb,
  1, 1, 'A1'
),
(
  '22222222-2222-2222-2222-222222222222', 'READING', 110,
  'Pourquoi le magasin est-il fermé aujourd’hui ?',
  'Chers clients, notre magasin est exceptionnellement fermé ce vendredi pour inventaire. Réouverture samedi à 9h.',
  '["Pour les vacances", "Pour travaux", "Pour inventaire", "Pour maladie"]'::jsonb,
  2, 1, 'A1'
),
(
  '22222222-2222-2222-2222-222222222222', 'READING', 111,
  'Que cherche la personne qui a écrit cette annonce ?',
  'Recherche vélo d’occasion en bon état pour aller au travail. Budget maximum : 150 $. Appeler Paul au 514-555-0199.',
  '["Une voiture", "Un appartement", "Un vélo d’occasion", "Un emploi"]'::jsonb,
  2, 1, 'A1'
),
(
  '22222222-2222-2222-2222-222222222222', 'READING', 112,
  'Comment peut-on payer ?',
  'Petit Marché : Paiement par carte bancaire ou en espèces uniquement. Pas de chèques.',
  '["Par chèque uniquement", "Par carte ou en espèces", "Par virement", "En ligne seulement"]'::jsonb,
  1, 1, 'A1'
),
(
  '22222222-2222-2222-2222-222222222222', 'READING', 113,
  'Quelle est la météo annoncée demain ?',
  'Météo Montréal : Demain, ciel nuageux avec de la pluie l’après-midi. Température : 12 °C.',
  '["Soleil et chaleur", "Neige le matin", "Nuages et pluie l’après-midi", "Vent très fort"]'::jsonb,
  2, 1, 'A1'
),
(
  '22222222-2222-2222-2222-222222222222', 'READING', 114,
  'Où doit-on mettre sa valise ?',
  'Dans le bus : Veuillez placer vos grandes valises dans le coffre avant de monter.',
  '["Sur un siège", "Dans le coffre", "Devant le chauffeur", "Sur le toit"]'::jsonb,
  1, 1, 'A1'
),
(
  '22222222-2222-2222-2222-222222222222', 'READING', 115,
  'Qui peut utiliser cette salle ?',
  'Salle de réunion B : Réservée uniquement au personnel du 3e étage.',
  '["Tous les clients", "Les visiteurs", "Le personnel du 3e étage", "Les étudiants"]'::jsonb,
  2, 1, 'A1'
),
(
  '22222222-2222-2222-2222-222222222222', 'READING', 116,
  'À quelle fréquence passe le bus numéro 10 ?',
  'Arrêt Gare — Ligne 10 : Un bus toutes les 15 minutes en semaine, toutes les 30 minutes le week-end.',
  '["Toutes les 5 minutes", "Toutes les 15 minutes en semaine", "Toutes les heures", "Une fois par jour"]'::jsonb,
  1, 1, 'A1'
),
(
  '22222222-2222-2222-2222-222222222222', 'READING', 117,
  'Que doit apporter Luc ?',
  'Bonjour Luc, merci d’apporter votre passeport et une photo d’identité pour votre inscription.',
  '["Son permis de conduire", "Son passeport et une photo", "Un ordinateur portable", "Un chèque"]'::jsonb,
  1, 1, 'A1'
),
(
  '22222222-2222-2222-2222-222222222222', 'READING', 118,
  'Combien de personnes peuvent manger à cette table ?',
  'Réservation confirmée : Restaurant Le Jardin, vendredi à 20h00, table pour 4 personnes.',
  '["2 personnes", "3 personnes", "4 personnes", "6 personnes"]'::jsonb,
  2, 1, 'A1'
),
(
  '22222222-2222-2222-2222-222222222222', 'READING', 119,
  'Qu’est-ce que la pharmacie propose ?',
  'Pharmacie Centrale : Vaccination sans rendez-vous du lundi au vendredi de 10h à 16h.',
  '["Des livres gratuits", "La vaccination sans rendez-vous", "Des lunettes de soleil", "Des cours de sport"]'::jsonb,
  1, 1, 'A1'
),
(
  '22222222-2222-2222-2222-222222222222', 'READING', 120,
  'Quel est le numéro de l’appartement à louer ?',
  'À louer : Studio lumineux, 2e étage, appartement 205. Loyer : 950 $ par mois.',
  '["200", "202", "205", "950"]'::jsonb,
  2, 1, 'A1'
)
ON CONFLICT (exam_id, module, position) DO NOTHING;