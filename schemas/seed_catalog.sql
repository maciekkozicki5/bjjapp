-- ============================================================
-- seed_catalog.sql
-- Bazowe pozycje i reprezentatywne techniki BJJ.
--
-- Używamy hardkodowanych UUID żeby seed był deterministyczny
-- i można go bezpiecznie odpalić wielokrotnie (idempotentny).
-- Struktura:
--   Level 1 → Pillars (Standing, Ground)
--   Level 2 → Positions (Takedowns, Half Guard, Mount...)
--   Level 3 → Sub-positions (Bottom Half Guard, High Mount...)
--   Techniques → 3-5 per sub-pozycja
-- ============================================================

BEGIN;

-- ============================================================
-- LEVEL 1: PILLARS
-- ============================================================
INSERT INTO catalog.positions (id, name, pillar, gi_nogi, level, display_order)
VALUES
    ('00000001-0000-0000-0000-000000000001', 'Standing', 'standing', 'both', 1, 1),
    ('00000001-0000-0000-0000-000000000002', 'Ground',   'ground',   'both', 1, 2)
ON CONFLICT (id) DO NOTHING;

-- ============================================================
-- LEVEL 2: POSITIONS
-- ============================================================
INSERT INTO catalog.positions (id, parent_id, name, pillar, gi_nogi, level, display_order)
VALUES
    -- Standing
    ('00000002-0000-0000-0000-000000000001',
     '00000001-0000-0000-0000-000000000001',
     'Takedowns', 'standing', 'both', 2, 1),

    ('00000002-0000-0000-0000-000000000002',
     '00000001-0000-0000-0000-000000000001',
     'Throws', 'standing', 'both', 2, 2),

    ('00000002-0000-0000-0000-000000000003',
     '00000001-0000-0000-0000-000000000001',
     'Guard Pulls', 'standing', 'both', 2, 3),

    -- Ground
    ('00000002-0000-0000-0000-000000000004',
     '00000001-0000-0000-0000-000000000002',
     'Full Guard', 'ground', 'both', 2, 1),

    ('00000002-0000-0000-0000-000000000005',
     '00000001-0000-0000-0000-000000000002',
     'Half Guard', 'ground', 'both', 2, 2),

    ('00000002-0000-0000-0000-000000000006',
     '00000001-0000-0000-0000-000000000002',
     'Side Control', 'ground', 'both', 2, 3),

    ('00000002-0000-0000-0000-000000000007',
     '00000001-0000-0000-0000-000000000002',
     'Mount', 'ground', 'both', 2, 4),

    ('00000002-0000-0000-0000-000000000008',
     '00000001-0000-0000-0000-000000000002',
     'North-South', 'ground', 'both', 2, 5),

    ('00000002-0000-0000-0000-000000000009',
     '00000001-0000-0000-0000-000000000002',
     'Back Control', 'ground', 'both', 2, 6),

    ('00000002-0000-0000-0000-000000000010',
     '00000001-0000-0000-0000-000000000002',
     'Turtle', 'ground', 'both', 2, 7)

ON CONFLICT (id) DO NOTHING;

-- ============================================================
-- LEVEL 3: SUB-POSITIONS
-- ============================================================
INSERT INTO catalog.positions (id, parent_id, name, pillar, gi_nogi, level, display_order)
VALUES
    -- Takedowns
    ('00000003-0000-0000-0000-000000000001',
     '00000002-0000-0000-0000-000000000001',
     'Single Leg', 'standing', 'both', 3, 1),

    ('00000003-0000-0000-0000-000000000002',
     '00000002-0000-0000-0000-000000000001',
     'Double Leg', 'standing', 'both', 3, 2),

    ('00000003-0000-0000-0000-000000000003',
     '00000002-0000-0000-0000-000000000001',
     'Ankle Pick', 'standing', 'both', 3, 3),

    -- Throws
    ('00000003-0000-0000-0000-000000000004',
     '00000002-0000-0000-0000-000000000002',
     'Hip Throw', 'standing', 'gi', 3, 1),

    ('00000003-0000-0000-0000-000000000005',
     '00000002-0000-0000-0000-000000000002',
     'Seoi Nage', 'standing', 'gi', 3, 2),

    ('00000003-0000-0000-0000-000000000006',
     '00000002-0000-0000-0000-000000000002',
     'Uchi Mata', 'standing', 'gi', 3, 3),

    -- Guard Pulls
    ('00000003-0000-0000-0000-000000000007',
     '00000002-0000-0000-0000-000000000003',
     'Closed Guard Pull', 'standing', 'both', 3, 1),

    ('00000003-0000-0000-0000-000000000008',
     '00000002-0000-0000-0000-000000000003',
     'De La Riva Pull', 'standing', 'gi', 3, 2),

    -- Full Guard
    ('00000003-0000-0000-0000-000000000009',
     '00000002-0000-0000-0000-000000000004',
     'Closed Guard Bottom', 'ground', 'both', 3, 1),

    ('00000003-0000-0000-0000-000000000010',
     '00000002-0000-0000-0000-000000000004',
     'Closed Guard Top', 'ground', 'both', 3, 2),

    ('00000003-0000-0000-0000-000000000011',
     '00000002-0000-0000-0000-000000000004',
     'Open Guard Bottom', 'ground', 'gi', 3, 3),

    -- Half Guard
    ('00000003-0000-0000-0000-000000000012',
     '00000002-0000-0000-0000-000000000005',
     'Bottom Half Guard', 'ground', 'both', 3, 1),

    ('00000003-0000-0000-0000-000000000013',
     '00000002-0000-0000-0000-000000000005',
     'Top Half Guard', 'ground', 'both', 3, 2),

    ('00000003-0000-0000-0000-000000000014',
     '00000002-0000-0000-0000-000000000005',
     'Deep Half Guard', 'ground', 'both', 3, 3),

    -- Side Control
    ('00000003-0000-0000-0000-000000000015',
     '00000002-0000-0000-0000-000000000006',
     'Bottom Side Control', 'ground', 'both', 3, 1),

    ('00000003-0000-0000-0000-000000000016',
     '00000002-0000-0000-0000-000000000006',
     'Top Side Control', 'ground', 'both', 3, 2),

    -- Mount
    ('00000003-0000-0000-0000-000000000017',
     '00000002-0000-0000-0000-000000000007',
     'Low Mount', 'ground', 'both', 3, 1),

    ('00000003-0000-0000-0000-000000000018',
     '00000002-0000-0000-0000-000000000007',
     'High Mount', 'ground', 'both', 3, 2),

    ('00000003-0000-0000-0000-000000000019',
     '00000002-0000-0000-0000-000000000007',
     'S-Mount', 'ground', 'both', 3, 3),

    -- North-South
    ('00000003-0000-0000-0000-000000000020',
     '00000002-0000-0000-0000-000000000008',
     'North-South Top', 'ground', 'both', 3, 1),

    ('00000003-0000-0000-0000-000000000021',
     '00000002-0000-0000-0000-000000000008',
     'North-South Bottom', 'ground', 'both', 3, 2),

    -- Back Control
    ('00000003-0000-0000-0000-000000000022',
     '00000002-0000-0000-0000-000000000009',
     'Back Mount', 'ground', 'both', 3, 1),

    ('00000003-0000-0000-0000-000000000023',
     '00000002-0000-0000-0000-000000000009',
     'Turtle Top Attack', 'ground', 'both', 3, 2),

    -- Turtle
    ('00000003-0000-0000-0000-000000000024',
     '00000002-0000-0000-0000-000000000010',
     'Turtle Bottom', 'ground', 'both', 3, 1)

ON CONFLICT (id) DO NOTHING;

-- ============================================================
-- TECHNIQUES
-- gen_random_uuid() bo nie muszą być deterministyczne —
-- techniki nie są nigdzie else referencjonowane w seedzie
-- ============================================================

INSERT INTO catalog.techniques (position_id, name, description, gi_nogi, youtube_url)
VALUES

    -- --------------------------------------------------------
    -- SINGLE LEG
    -- --------------------------------------------------------
    ('00000003-0000-0000-0000-000000000001',
     'High Single',
     'Atak na nogę z wysokim poziomem bioder, wejście od zewnątrz.',
     'both', NULL),

    ('00000003-0000-0000-0000-000000000001',
     'Low Single',
     'Niskie wejście na nogę, ciało równolegle do maty.',
     'both', NULL),

    ('00000003-0000-0000-0000-000000000001',
     'Outside Single',
     'Atak na zewnętrzną nogę, finish od strony pięty.',
     'both', NULL),

    -- --------------------------------------------------------
    -- DOUBLE LEG
    -- --------------------------------------------------------
    ('00000003-0000-0000-0000-000000000002',
     'Standard Double Leg',
     'Klasyczne wejście na obie nogi z penetration stepem.',
     'both', NULL),

    ('00000003-0000-0000-0000-000000000002',
     'Blast Double',
     'Eksplozywne wejście bez kolana, kontynuacja do przodu.',
     'both', NULL),

    ('00000003-0000-0000-0000-000000000002',
     'Body Lock Takedown',
     'Objęcie bioder z finishem przez trip lub reap.',
     'both', NULL),

    -- --------------------------------------------------------
    -- ANKLE PICK
    -- --------------------------------------------------------
    ('00000003-0000-0000-0000-000000000003',
     'Ankle Pick z kołnierza',
     'Złapanie za kołnierz, ciągnięcie i podniesienie kostki.',
     'gi', NULL),

    ('00000003-0000-0000-0000-000000000003',
     'Ankle Pick z klincha',
     'Z underhook, obciążenie nogi i podniesienie kostki.',
     'both', NULL),

    -- --------------------------------------------------------
    -- HIP THROW (O-Goshi)
    -- --------------------------------------------------------
    ('00000003-0000-0000-0000-000000000004',
     'O-Goshi',
     'Klasyczny rzut biodrowy — wejście z obejściem pasa.',
     'gi', NULL),

    ('00000003-0000-0000-0000-000000000004',
     'Koshi Guruma',
     'Rzut z głową opponenta objętą ramieniem.',
     'gi', NULL),

    -- --------------------------------------------------------
    -- SEOI NAGE
    -- --------------------------------------------------------
    ('00000003-0000-0000-0000-000000000005',
     'Ippon Seoi Nage',
     'Rzut przez plecy jednym ramieniem, na kolanie.',
     'gi', NULL),

    ('00000003-0000-0000-0000-000000000005',
     'Morote Seoi Nage',
     'Rzut przez plecy oburącz, niższe centrum ciężkości.',
     'gi', NULL),

    -- --------------------------------------------------------
    -- UCHI MATA
    -- --------------------------------------------------------
    ('00000003-0000-0000-0000-000000000006',
     'Uchi Mata klasyczny',
     'Zamach wewnętrzną częścią uda, rotacja bioder.',
     'gi', NULL),

    ('00000003-0000-0000-0000-000000000006',
     'Uchi Mata do Single Leg',
     'Fałszywy Uchi Mata przechodzący w atak na nogę.',
     'gi', NULL),

    -- --------------------------------------------------------
    -- CLOSED GUARD PULL
    -- --------------------------------------------------------
    ('00000003-0000-0000-0000-000000000007',
     'Standardowy Guard Pull',
     'Złapanie za kolnierz/rękaw, skok do closed guard.',
     'both', NULL),

    ('00000003-0000-0000-0000-000000000007',
     'Collar Drag Guard Pull',
     'Collar drag do zmiany kąta, wejście do guard.',
     'gi', NULL),

    -- --------------------------------------------------------
    -- DE LA RIVA PULL
    -- --------------------------------------------------------
    ('00000003-0000-0000-0000-000000000008',
     'DLR Pull z collar grip',
     'Wejście do De La Riva z chwytem za kołnierz.',
     'gi', NULL),

    -- --------------------------------------------------------
    -- CLOSED GUARD BOTTOM
    -- --------------------------------------------------------
    ('00000003-0000-0000-0000-000000000009',
     'Hip Bump Sweep',
     'Wybicie bioder do siadu, zamiana pozycji na top.',
     'both', NULL),

    ('00000003-0000-0000-0000-000000000009',
     'Kimura z Closed Guard',
     'Chwyt Kimura na nadgarstek, pressure na bark.',
     'both', NULL),

    ('00000003-0000-0000-0000-000000000009',
     'Triangle Choke',
     'Trójkąt nogami na szyję i ramię opponenta.',
     'both', NULL),

    ('00000003-0000-0000-0000-000000000009',
     'Armbar z Closed Guard',
     'Obrót, wyjście biodra, wyprostowanie ramienia.',
     'both', NULL),

    ('00000003-0000-0000-0000-000000000009',
     'Guillotine z Closed Guard',
     'Chwyt szyi z arm-in lub bez, duszenie.',
     'both', NULL),

    -- --------------------------------------------------------
    -- CLOSED GUARD TOP
    -- --------------------------------------------------------
    ('00000003-0000-0000-0000-000000000010',
     'Toreando Pass',
     'Chwyt kolan, przerzut nóg w bok, przejście do side.',
     'both', NULL),

    ('00000003-0000-0000-0000-000000000010',
     'Knee Slice Pass',
     'Kolano przecina przez nogę, przejście do side control.',
     'both', NULL),

    ('00000003-0000-0000-0000-000000000010',
     'Double Under Pass',
     'Obie nogi pod pachami, stack i przejście.',
     'both', NULL),

    -- --------------------------------------------------------
    -- OPEN GUARD BOTTOM (Gi)
    -- --------------------------------------------------------
    ('00000003-0000-0000-0000-000000000011',
     'De La Riva Guard',
     'Hak DLR na zewnętrznej nodze, chwyt sleeve+collar.',
     'gi', NULL),

    ('00000003-0000-0000-0000-000000000011',
     'Spider Guard',
     'Stopy na bicepsach, kontrola rękawów.',
     'gi', NULL),

    ('00000003-0000-0000-0000-000000000011',
     'Lasso Guard',
     'Noga owija ramię opponenta przez sleeve.',
     'gi', NULL),

    -- --------------------------------------------------------
    -- BOTTOM HALF GUARD
    -- --------------------------------------------------------
    ('00000003-0000-0000-0000-000000000012',
     'Old School Sweep',
     'Underhook, wyjście na kolano, obalenie do top.',
     'both', NULL),

    ('00000003-0000-0000-0000-000000000012',
     'Kimura z Half Guard',
     'Kimura na górną rękę, sweep lub submission.',
     'both', NULL),

    ('00000003-0000-0000-0000-000000000012',
     'Electric Chair',
     'Rozszarpanie nóg z Half Guard do Dog Fight.',
     'nogi', NULL),

    ('00000003-0000-0000-0000-000000000012',
     'Dog Fight Position',
     'Wyjście na cztery punkty z underhookiem, walka o pozycję.',
     'both', NULL),

    -- --------------------------------------------------------
    -- TOP HALF GUARD
    -- --------------------------------------------------------
    ('00000003-0000-0000-0000-000000000013',
     'Cross Face',
     'Ramię przez twarz, blokada underhook, flatten opponenta.',
     'both', NULL),

    ('00000003-0000-0000-0000-000000000013',
     'Darce Choke',
     'Arm-in choke z pozycji top half przez głowę.',
     'nogi', NULL),

    ('00000003-0000-0000-0000-000000000013',
     'Knee Slide z Half Guard',
     'Uwolnienie nogi i przejście do Side Control.',
     'both', NULL),

    -- --------------------------------------------------------
    -- DEEP HALF GUARD
    -- --------------------------------------------------------
    ('00000003-0000-0000-0000-000000000014',
     'Homer Simpson Sweep',
     'Z Deep Half, wybicie nogi i zamiana na top.',
     'both', NULL),

    ('00000003-0000-0000-0000-000000000014',
     'Back Take z Deep Half',
     'Wyjście za plecy z Deep Half Guard.',
     'both', NULL),

    ('00000003-0000-0000-0000-000000000014',
     'Waiter Sweep',
     'Uniesionie nogi, rotacja do top pozycji.',
     'both', NULL),

    -- --------------------------------------------------------
    -- BOTTOM SIDE CONTROL
    -- --------------------------------------------------------
    ('00000003-0000-0000-0000-000000000015',
     'Elbow-Knee Escape',
     'Łokieć do kolana, odtworzenie Half Guard lub pełnego guardu.',
     'both', NULL),

    ('00000003-0000-0000-0000-000000000015',
     'Bridge and Roll',
     'Most i rotacja, obalenie opponenta na plecy.',
     'both', NULL),

    ('00000003-0000-0000-0000-000000000015',
     'Ghost Escape',
     'Wyjście przez ramię, rotacja do turtle lub guard.',
     'nogi', NULL),

    -- --------------------------------------------------------
    -- TOP SIDE CONTROL
    -- --------------------------------------------------------
    ('00000003-0000-0000-0000-000000000016',
     'Americana',
     'Dźwignia na bark w pozycji top side control.',
     'both', NULL),

    ('00000003-0000-0000-0000-000000000016',
     'Kimura z Side Control',
     'Kimura z top, przejście do back lub submission.',
     'both', NULL),

    ('00000003-0000-0000-0000-000000000016',
     'North-South Choke',
     'Duszenie szyją z przejścia North-South.',
     'nogi', NULL),

    ('00000003-0000-0000-0000-000000000016',
     'Arm Triangle z Side Control',
     'Ramię i głowa zamknięte, duszenie trójkątem.',
     'both', NULL),

    -- --------------------------------------------------------
    -- LOW MOUNT
    -- --------------------------------------------------------
    ('00000003-0000-0000-0000-000000000017',
     'Trap and Roll',
     'Złapanie ręki i nogi, most i obalenie do guard.',
     'both', NULL),

    ('00000003-0000-0000-0000-000000000017',
     'Elbow Escape z Mount',
     'Łokieć do środka, odtworzenie Half Guard.',
     'both', NULL),

    -- --------------------------------------------------------
    -- HIGH MOUNT
    -- --------------------------------------------------------
    ('00000003-0000-0000-0000-000000000018',
     'Armbar z High Mount',
     'Wejście na ramię, rotacja, wyprostowanie łokcia.',
     'both', NULL),

    ('00000003-0000-0000-0000-000000000018',
     'Ezekiel Choke',
     'Duszenie przez rękaw z pozycji Mount.',
     'gi', NULL),

    ('00000003-0000-0000-0000-000000000018',
     'Cross Collar Choke',
     'Dwa palce głęboko w kołnierz, duszenie krzyżowe.',
     'gi', NULL),

    -- --------------------------------------------------------
    -- S-MOUNT
    -- --------------------------------------------------------
    ('00000003-0000-0000-0000-000000000019',
     'Armbar z S-Mount',
     'Noga przez głowę, kontrola ramienia, armbar.',
     'both', NULL),

    ('00000003-0000-0000-0000-000000000019',
     'Triangle z S-Mount',
     'Przejście do trójkąta gdy opponent broni armbara.',
     'both', NULL),

    -- --------------------------------------------------------
    -- NORTH-SOUTH TOP
    -- --------------------------------------------------------
    ('00000003-0000-0000-0000-000000000020',
     'North-South Choke',
     'Ramię pod szyją, duszenie ciałem.',
     'nogi', NULL),

    ('00000003-0000-0000-0000-000000000020',
     'Kimura z North-South',
     'Kimura na górną rękę z pozycji NS.',
     'both', NULL),

    ('00000003-0000-0000-0000-000000000020',
     'Przejście do Mount',
     'Rotacja bioder z NS bezpośrednio na Mount.',
     'both', NULL),

    -- --------------------------------------------------------
    -- NORTH-SOUTH BOTTOM
    -- --------------------------------------------------------
    ('00000003-0000-0000-0000-000000000021',
     'Wyjście do Guard z NS',
     'Rotacja bioder, złapanie głowy, odtworzenie guardu.',
     'both', NULL),

    -- --------------------------------------------------------
    -- BACK MOUNT
    -- --------------------------------------------------------
    ('00000003-0000-0000-0000-000000000022',
     'Rear Naked Choke',
     'Klasyczne duszenie z pleców — seatbelt i blade ręki.',
     'nogi', NULL),

    ('00000003-0000-0000-0000-000000000022',
     'Bow and Arrow Choke',
     'Kołnierz i noga, duszenie przez rozciągnięcie ciała.',
     'gi', NULL),

    ('00000003-0000-0000-0000-000000000022',
     'Body Triangle',
     'Trójkąt nogami na tułów — kontrola zamiast haków.',
     'both', NULL),

    -- --------------------------------------------------------
    -- TURTLE TOP ATTACK
    -- --------------------------------------------------------
    ('00000003-0000-0000-0000-000000000023',
     'Clock Choke',
     'Duszenie kołnierzem z pozycji Turtle Top.',
     'gi', NULL),

    ('00000003-0000-0000-0000-000000000023',
     'Arm Drag do Back Take',
     'Arm drag z Turtle, wejście za plecy z seatbeltem.',
     'both', NULL),

    ('00000003-0000-0000-0000-000000000023',
     'Darc Choke z Turtle',
     'Arm-in choke gdy opponent jest w żółwiu.',
     'nogi', NULL),

    -- --------------------------------------------------------
    -- TURTLE BOTTOM
    -- --------------------------------------------------------
    ('00000003-0000-0000-0000-000000000024',
     'Stand Up z Turtle',
     'Wstanie na nogi z Turtle gdy pressure opada.',
     'both', NULL),

    ('00000003-0000-0000-0000-000000000024',
     'Roll do Guard z Turtle',
     'Rotacja przez bark, odtworzenie pozycji Guard.',
     'both', NULL),

    ('00000003-0000-0000-0000-000000000024',
     'Peterson Roll',
     'Kontrowanie backtake przez roll w drugą stronę.',
     'both', NULL);

COMMIT;
