const API_BASE =
  window.location.protocol === "file:" ||
  window.location.port !== "8080"
    ? "http://localhost:8080"
    : "";

async function loadAlbums() {
  const container = document.getElementById("allAlbums");
  container.innerHTML = "<p>Loading albums...</p>";

  try {
    const response = await fetch(`${API_BASE}/albums`);
    if (!response.ok) {
      throw new Error("Failed to load albums");
    }

    const albums = await response.json();

    if (albums.length === 0) {
      container.innerHTML = "<p>No albums yet.</p>";
      return;
    }

    container.innerHTML = `
      <table border="1" cellpadding="8" cellspacing="0">
        <thead>
          <tr>
            <th>ID</th>
            <th>Title</th>
            <th>Artist</th>
            <th>Price</th>
            <th></th>
          </tr>
        </thead>
        <tbody>
          ${albums
            .map(
              (album) => `
            <tr>
              <td>${album.id}</td>
              <td>${album.title}</td>
              <td>${album.artist}</td>
              <td>$${Number(album.price).toFixed(2)}</td>
              <td><button type="button" class="delete-btn" data-id="${album.id}">Delete</button></td>
            </tr>`
            )
            .join("")}
        </tbody>
      </table>`;
  } catch {
    container.innerHTML =
      "<p>Could not load albums. Start the server with <code>go run ./cmd/server</code>, then open <a href=\"http://localhost:8080\">http://localhost:8080</a>.</p>";
  }
}

async function addAlbum(event) {
  event.preventDefault();

  const title = document.getElementById("title").value.trim();
  const artist = document.getElementById("artist").value.trim();
  const price = parseFloat(document.getElementById("price").value);

  if (!title || !artist || Number.isNaN(price)) {
    return;
  }

  const response = await fetch(`${API_BASE}/albums`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ title, artist, price }),
  });

  if (!response.ok) {
    return;
  }

  document.getElementById("title").value = "";
  document.getElementById("artist").value = "";
  document.getElementById("price").value = "";

  await loadAlbums();
}

async function deleteAlbum(id) {
  const response = await fetch(`${API_BASE}/albums/${id}`, {
    method: "DELETE",
  });

  if (!response.ok) {
    return;
  }

  await loadAlbums();
}

async function handleAlbumsClick(event) {
  const button = event.target.closest(".delete-btn");
  if (!button) {
    return;
  }

  const id = button.dataset.id;
  if (!id) {
    return;
  }

  await deleteAlbum(id);
}

function initPage() {
  loadAlbums();
  document.getElementById("allAlbums").addEventListener("click", handleAlbumsClick);
  document.getElementById("albumForm").addEventListener("submit", addAlbum);
}

if (document.readyState === "loading") {
  document.addEventListener("DOMContentLoaded", initPage);
} else {
  initPage();
}
