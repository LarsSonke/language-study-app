<?php
declare(strict_types=1);
require_once __DIR__ . '/../db.php';

// Delete an AI result
$success = '';
if ($_SERVER['REQUEST_METHOD'] === 'POST' && ($_POST['action'] ?? '') === 'delete') {
    $id = (int) ($_POST['id'] ?? 0);
    if ($id > 0) {
        $stmt = db()->prepare('DELETE FROM ai_results WHERE id = :id');
        $stmt->execute([':id' => $id]);
        $success = "AI result #$id deleted.";
    }
}

$results = db()->query(
    'SELECT ar.*, w.german_word FROM ai_results ar
     LEFT JOIN words w ON w.id = ar.word_id
     ORDER BY ar.created_at DESC LIMIT 200'
)->fetchAll();
?>
<!doctype html>
<html lang="en">
<head>
<meta charset="UTF-8">
<title>AI Results — Admin Panel</title>
<style>
  *, *::before, *::after { box-sizing: border-box; margin: 0; padding: 0; }
  body { font-family: system-ui, sans-serif; background: #f1f5f9; color: #1e293b; }
  .layout { display: grid; grid-template-columns: 220px 1fr; min-height: 100vh; }
  .sidebar { background: #1e293b; color: #cbd5e1; padding: 1.5rem 1rem; }
  .sidebar h1 { color: white; font-size: 1.1rem; margin-bottom: 1rem; }
  .nav-link { display: block; padding: .5rem .75rem; border-radius: 6px; color: #94a3b8; font-size: .9rem; }
  .nav-link:hover, .nav-link.active { background: #334155; color: white; text-decoration: none; }
  a { color: #2563eb; }
  .main { padding: 2rem; display: flex; flex-direction: column; gap: 1.5rem; }
  h2 { font-size: 1.4rem; }
  .card { background: white; border: 1px solid #e2e8f0; border-radius: 8px; padding: 1.5rem; }
  .msg-success { background: #f0fdf4; border: 1px solid #86efac; color: #15803d; padding: .75rem 1rem; border-radius: 6px; }
  table { width: 100%; border-collapse: collapse; font-size: .875rem; }
  th { text-align: left; padding: .6rem .75rem; background: #f8fafc; border-bottom: 2px solid #e2e8f0; font-weight: 600; }
  td { padding: .6rem .75rem; border-bottom: 1px solid #f1f5f9; vertical-align: top; max-width: 300px; word-break: break-word; }
  tr:hover td { background: #f8fafc; }
  .btn { border: none; padding: .4rem .75rem; border-radius: 6px; cursor: pointer; font-size: .8rem; font-weight: 500; }
  .btn-danger { background: #dc2626; color: white; }
  pre { background: #f8fafc; padding: .5rem; border-radius: 4px; font-size: .75rem; max-height: 120px; overflow: auto; white-space: pre-wrap; }
  .badge { display: inline-block; padding: .15rem .5rem; border-radius: 999px; font-size: .75rem; font-weight: 600; }
  .sentence { background: #eff6ff; color: #1d4ed8; }
  .grammar  { background: #fdf4ff; color: #7e22ce; }
</style>
</head>
<body>
<div class="layout">
  <aside class="sidebar">
    <h1>🇩🇪 Admin Panel</h1>
    <a href="index.php" class="nav-link">📚 Vocabulary</a>
    <a href="ai_results.php" class="nav-link active">🤖 AI Results</a>
  </aside>

  <div class="main">
    <h2>AI Analysis Results</h2>
    <?php if ($success): ?>
      <p class="msg-success"><?= htmlspecialchars($success, ENT_QUOTES, 'UTF-8') ?></p>
    <?php endif; ?>

    <div class="card">
      <table>
        <thead>
          <tr>
            <th>#</th><th>Type</th><th>Input</th><th>Word</th><th>Result (JSON)</th><th>Date</th><th>Del</th>
          </tr>
        </thead>
        <tbody>
        <?php if (empty($results)): ?>
          <tr><td colspan="7" style="text-align:center;color:#94a3b8">No AI results yet.</td></tr>
        <?php endif; ?>
        <?php foreach ($results as $r): ?>
          <tr>
            <td><?= (int) $r['id'] ?></td>
            <td><span class="badge <?= htmlspecialchars($r['result_type'], ENT_QUOTES, 'UTF-8') ?>">
              <?= htmlspecialchars($r['result_type'], ENT_QUOTES, 'UTF-8') ?>
            </span></td>
            <td><?= htmlspecialchars($r['input_text'], ENT_QUOTES, 'UTF-8') ?></td>
            <td><?= htmlspecialchars((string)($r['german_word'] ?? '—'), ENT_QUOTES, 'UTF-8') ?></td>
            <td><pre><?= htmlspecialchars($r['result_json'], ENT_QUOTES, 'UTF-8') ?></pre></td>
            <td><?= htmlspecialchars(substr($r['created_at'], 0, 10), ENT_QUOTES, 'UTF-8') ?></td>
            <td>
              <form method="POST" onsubmit="return confirm('Delete?')">
                <input type="hidden" name="action" value="delete">
                <input type="hidden" name="id" value="<?= (int)$r['id'] ?>">
                <button class="btn btn-danger">✕</button>
              </form>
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
