<?php
declare(strict_types=1);
require_once __DIR__ . '/../db.php';

// ── Handle POST actions (add / update / delete) ───────────────────────────
$error   = '';
$success = '';

if ($_SERVER['REQUEST_METHOD'] === 'POST') {
    $action = $_POST['action'] ?? '';

    if ($action === 'add') {
        $german      = trim($_POST['german_word'] ?? '');
        $translation = trim($_POST['translation'] ?? '');
        $example     = trim($_POST['example_sentence'] ?? '');
        $difficulty  = (int) ($_POST['difficulty'] ?? 1);

        if ($german === '' || $translation === '') {
            $error = 'German word and translation are required.';
        } elseif ($difficulty < 1 || $difficulty > 3) {
            $error = 'Difficulty must be 1, 2, or 3.';
        } else {
            $stmt = db()->prepare(
                'INSERT INTO words (user_id, german_word, translation, example_sentence, difficulty)
                 VALUES (1, :g, :t, :e, :d)'
            );
            $stmt->execute([':g' => $german, ':t' => $translation, ':e' => $example, ':d' => $difficulty]);
            $success = "Word «{$german}» added.";
        }
    }

    if ($action === 'delete') {
        $id = (int) ($_POST['id'] ?? 0);
        if ($id > 0) {
            $stmt = db()->prepare('DELETE FROM words WHERE id = :id');
            $stmt->execute([':id' => $id]);
            $success = "Word #$id deleted.";
        }
    }

    if ($action === 'toggle_learned') {
        $id = (int) ($_POST['id'] ?? 0);
        if ($id > 0) {
            $stmt = db()->prepare('UPDATE words SET learned = NOT learned WHERE id = :id');
            $stmt->execute([':id' => $id]);
            $success = "Word #$id updated.";
        }
    }
}

// ── Fetch all words ───────────────────────────────────────────────────────
$search = trim($_GET['q'] ?? '');
if ($search !== '') {
    $stmt = db()->prepare(
        'SELECT * FROM words WHERE german_word LIKE :q OR translation LIKE :q ORDER BY created_at DESC'
    );
    $stmt->execute([':q' => "%{$search}%"]);
} else {
    $stmt = db()->query('SELECT * FROM words ORDER BY created_at DESC');
}
$words = $stmt->fetchAll();

// ── Counts for sidebar ─────────────────────────────────────────────────────
$totalWords   = (int) db()->query('SELECT COUNT(*) FROM words')->fetchColumn();
$learnedWords = (int) db()->query('SELECT COUNT(*) FROM words WHERE learned = 1')->fetchColumn();
$totalUsers   = (int) db()->query('SELECT COUNT(*) FROM users')->fetchColumn();
$totalAI      = (int) db()->query('SELECT COUNT(*) FROM ai_results')->fetchColumn();
?>
<!doctype html>
<html lang="en">
<head>
<meta charset="UTF-8">
<meta name="viewport" content="width=device-width, initial-scale=1.0">
<title>Admin Panel — German Learning</title>
<style>
  *, *::before, *::after { box-sizing: border-box; margin: 0; padding: 0; }
  body { font-family: system-ui, sans-serif; background: #f1f5f9; color: #1e293b; }
  a { color: #2563eb; text-decoration: none; }
  a:hover { text-decoration: underline; }

  .layout { display: grid; grid-template-columns: 220px 1fr; min-height: 100vh; }

  /* Sidebar */
  .sidebar { background: #1e293b; color: #cbd5e1; padding: 1.5rem 1rem; display: flex; flex-direction: column; gap: 1rem; }
  .sidebar h1 { color: white; font-size: 1.1rem; margin-bottom: .5rem; }
  .nav-link { display: block; padding: .5rem .75rem; border-radius: 6px; color: #94a3b8; font-size: .9rem; }
  .nav-link:hover, .nav-link.active { background: #334155; color: white; text-decoration: none; }
  .sidebar-stat { background: #334155; border-radius: 6px; padding: .75rem; font-size: .85rem; }
  .sidebar-stat strong { display: block; font-size: 1.5rem; color: white; }

  /* Main */
  .main { padding: 2rem; display: flex; flex-direction: column; gap: 1.5rem; }
  h2 { font-size: 1.4rem; }
  h3 { font-size: 1rem; margin-bottom: .75rem; }

  .card { background: white; border: 1px solid #e2e8f0; border-radius: 8px; padding: 1.5rem; }

  /* Messages */
  .msg-success { background: #f0fdf4; border: 1px solid #86efac; color: #15803d; padding: .75rem 1rem; border-radius: 6px; }
  .msg-error   { background: #fef2f2; border: 1px solid #fca5a5; color: #dc2626; padding: .75rem 1rem; border-radius: 6px; }

  /* Form */
  .add-form { display: grid; grid-template-columns: 1fr 1fr; gap: .75rem; }
  .add-form input, .add-form select { padding: .5rem .75rem; border: 1px solid #e2e8f0; border-radius: 6px; font-size: .95rem; width: 100%; }
  .add-form label { font-size: .85rem; font-weight: 500; display: flex; flex-direction: column; gap: .25rem; }
  .add-form .full { grid-column: span 2; }
  .btn { border: none; padding: .5rem 1rem; border-radius: 6px; cursor: pointer; font-size: .875rem; font-weight: 500; }
  .btn-primary { background: #2563eb; color: white; }
  .btn-danger  { background: #dc2626; color: white; }
  .btn-secondary { background: #e2e8f0; color: #1e293b; }
  .btn:hover { opacity: .85; }

  /* Search */
  .search-bar { display: flex; gap: .75rem; }
  .search-bar input { flex: 1; padding: .5rem .75rem; border: 1px solid #e2e8f0; border-radius: 6px; font-size: .95rem; }

  /* Table */
  table { width: 100%; border-collapse: collapse; font-size: .875rem; }
  th { text-align: left; padding: .6rem .75rem; background: #f8fafc; border-bottom: 2px solid #e2e8f0; font-weight: 600; }
  td { padding: .6rem .75rem; border-bottom: 1px solid #f1f5f9; vertical-align: top; }
  tr:hover td { background: #f8fafc; }
  .badge { display: inline-block; padding: .15rem .5rem; border-radius: 999px; font-size: .75rem; font-weight: 600; }
  .d1 { background: #dcfce7; color: #15803d; }
  .d2 { background: #fef9c3; color: #a16207; }
  .d3 { background: #fee2e2; color: #b91c1c; }
  .learned-yes { color: #16a34a; font-weight: 600; }
  .learned-no  { color: #94a3b8; }
  .actions { display: flex; gap: .5rem; }
</style>
</head>
<body>
<div class="layout">
  <!-- Sidebar -->
  <aside class="sidebar">
    <h1>🇩🇪 Admin Panel</h1>
    <nav>
      <a href="index.php" class="nav-link active">📚 Vocabulary</a>
      <a href="ai_results.php" class="nav-link">🤖 AI Results</a>
    </nav>
    <div class="sidebar-stat">
      <strong><?= $totalWords ?></strong> Total words
    </div>
    <div class="sidebar-stat">
      <strong><?= $learnedWords ?></strong> Learned words
    </div>
    <div class="sidebar-stat">
      <strong><?= $totalUsers ?></strong> Users
    </div>
    <div class="sidebar-stat">
      <strong><?= $totalAI ?></strong> AI results
    </div>
  </aside>

  <!-- Main content -->
  <div class="main">
    <h2>Vocabulary Management</h2>

    <?php if ($success): ?>
      <p class="msg-success"><?= e($success) ?></p>
    <?php endif; ?>
    <?php if ($error): ?>
      <p class="msg-error"><?= e($error) ?></p>
    <?php endif; ?>

    <!-- Add word form -->
    <div class="card">
      <h3>Add New Word</h3>
      <form method="POST" action="">
        <input type="hidden" name="action" value="add">
        <div class="add-form">
          <label>German Word <input type="text" name="german_word" required maxlength="200"></label>
          <label>Translation  <input type="text" name="translation" required maxlength="200"></label>
          <label class="full">Example Sentence
            <input type="text" name="example_sentence" maxlength="500" placeholder="Optional">
          </label>
          <label>Difficulty
            <select name="difficulty">
              <option value="1">1 — Easy</option>
              <option value="2">2 — Medium</option>
              <option value="3">3 — Hard</option>
            </select>
          </label>
          <div style="display:flex;align-items:flex-end">
            <button type="submit" class="btn btn-primary">Add Word</button>
          </div>
        </div>
      </form>
    </div>

    <!-- Search + table -->
    <div class="card">
      <h3>All Words (<?= count($words) ?>)</h3>
      <form method="GET" action="" class="search-bar" style="margin-bottom:1rem">
        <input type="search" name="q" value="<?= e($search) ?>" placeholder="Search words…">
        <button type="submit" class="btn btn-secondary">Search</button>
        <?php if ($search): ?><a href="index.php" class="btn btn-secondary">Clear</a><?php endif; ?>
      </form>

      <table>
        <thead>
          <tr>
            <th>#</th>
            <th>German</th>
            <th>Translation</th>
            <th>Example</th>
            <th>Difficulty</th>
            <th>Learned</th>
            <th>Created</th>
            <th>Actions</th>
          </tr>
        </thead>
        <tbody>
        <?php if (empty($words)): ?>
          <tr><td colspan="8" style="text-align:center;color:#94a3b8">No words found.</td></tr>
        <?php endif; ?>
        <?php foreach ($words as $w): ?>
          <tr>
            <td><?= (int) $w['id'] ?></td>
            <td><strong><?= e($w['german_word']) ?></strong></td>
            <td><?= e($w['translation']) ?></td>
            <td><?= e($w['example_sentence']) ?></td>
            <td>
              <span class="badge d<?= (int)$w['difficulty'] ?>">
                <?= ['', 'Easy', 'Medium', 'Hard'][(int)$w['difficulty']] ?>
              </span>
            </td>
            <td class="<?= $w['learned'] ? 'learned-yes' : 'learned-no' ?>">
              <?= $w['learned'] ? '✓ Yes' : '— No' ?>
            </td>
            <td><?= e(substr($w['created_at'], 0, 10)) ?></td>
            <td>
              <div class="actions">
                <form method="POST">
                  <input type="hidden" name="action" value="toggle_learned">
                  <input type="hidden" name="id" value="<?= (int)$w['id'] ?>">
                  <button class="btn btn-secondary" type="submit" title="Toggle learned">
                    <?= $w['learned'] ? '↩' : '✓' ?>
                  </button>
                </form>
                <form method="POST" onsubmit="return confirm('Delete this word?')">
                  <input type="hidden" name="action" value="delete">
                  <input type="hidden" name="id" value="<?= (int)$w['id'] ?>">
                  <button class="btn btn-danger" type="submit">✕</button>
                </form>
              </div>
            </td>
          </tr>
        <?php endforeach; ?>
        </tbody>
      </table>
    </div>
  </div>
</div>
</body>
</html>
