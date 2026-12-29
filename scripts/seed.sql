-- Fixed UUIDs so you can test and re-run safely
INSERT INTO users (id, email, password_hash, full_name, target_exam)
VALUES ('11111111-1111-1111-1111-111111111111', 'tester@capnclc.dev', 'dev-hash', 'Beta Tester', 'TEF')
ON CONFLICT (email) DO NOTHING;

INSERT INTO exams (id, type, title, description, is_published)
VALUES (
    '22222222-2222-2222-2222-222222222222',
    'TEF',
    'TEF Canada - Mini Diagnostic Test',
    '5-question Reading comprehension sample (A2–C1)',
    TRUE
) ON CONFLICT (id) DO NOTHING;

INSERT INTO questions (exam_id, module, position, prompt_text, passage_text, options, correct_option, points, cefr_level)
VALUES
(
    '22222222-2222-2222-2222-222222222222', 'READING', 1,
    'Pourquoi ce message a-t-il été envoyé ?',
    'Bonjour, la bibliothèque municipale fermera exceptionnellement à 16 h ce vendredi en raison d''une panne de chauffage. Les retours de livres peuvent se faire dans la boîte extérieure.',
    '["Pour annoncer une fermeture anticipée", "Pour recruter des bénévoles", "Pour changer les tarifs d''inscription", "Pour annuler un atelier de lecture"]'::jsonb,
    0, 50, 'A2'
),
(
    '22222222-2222-2222-2222-222222222222', 'READING', 2,
    'Que doit faire un employé qui souhaite télétravailler ?',
    'À compter du 1er mars, le télétravail est autorisé deux jours par semaine. Toutefois, chaque salarié doit soumettre sa demande au responsable d''équipe au moins 48 heures à l''avance via le portail RH.',
    '["Envoyer un courriel à la direction générale", "Faire une demande sur le portail RH 48 h avant", "Travailler au bureau uniquement le lundi", "Signer un nouveau contrat de travail"]'::jsonb,
    1, 50, 'B1'
),
(
    '22222222-2222-2222-2222-222222222222', 'READING', 3,
    'Quelle est l''opinion principale de l''auteur sur les pistes cyclables ?',
    'Bien que certains commerçants craignent une baisse de fréquentation liée à la suppression de places de stationnement, les études menées dans plusieurs grandes villes canadiennes montrent au contraire une hausse des achats de proximité depuis l''aménagement de voies cyclables sécurisées.',
    '["Elles nuisent gravement aux commerces locaux", "Elles coûtent trop cher aux municipalités", "Elles favorisent finalement le commerce local", "Elles devraient être réservées aux week-ends"]'::jsonb,
    2, 50, 'B2'
),
(
    '22222222-2222-2222-2222-222222222222', 'READING', 4,
    'Que signifie l''expression « faire l''unanimité » dans ce contexte ?',
    'Le projet de loi visant à subventionner les énergies renouvelables n''a pas fait l''unanimité au sein du parlement : plusieurs députés jugent le calendrier de transition trop ambitieux.',
    '["Obtenir l''accord de tout le monde", "Être reporté à l''année suivante", "Créer une nouvelle taxe", "Être voté en urgence"]'::jsonb,
    0, 50, 'B2'
),
(
    '22222222-2222-2222-2222-222222222222', 'READING', 5,
    'Quelle nuance l''auteur apporte-t-il au développement de l''IA en éducation ?',
    'Si l''intelligence artificielle promet une personnalisation sans précédent des parcours d''apprentissage, son intégration précipitée risque d''exacerber les inégalités numériques si la formation des enseignants ne suit pas le même rythme.',
    '["L''IA va remplacer les enseignants d''ici peu", "Les bénéfices dépendent de la formation des enseignants", "Les étudiants refusent d''utiliser ces outils", "La technologie est déjà accessible à tous de manière égale"]'::jsonb,
    1, 60, 'C1'
)
ON CONFLICT (exam_id, module, position) DO NOTHING;