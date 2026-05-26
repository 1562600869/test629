(function () {
  const severityMap = {
    low: "低",
    medium: "中",
    high: "高",
    critical: "紧急",
  };
  const statusMap = {
    pending: "待处理",
    processing: "处理中",
    fixed: "已修复",
    closed: "已关闭",
  };

  const listEl = document.getElementById("bug-list");
  const emptyEl = document.getElementById("empty-tip");
  const form = document.getElementById("bug-form");
  const searchInput = document.getElementById("search-input");
  const statusFilter = document.getElementById("status-filter");
  const refreshBtn = document.getElementById("refresh-btn");
  const toastEl = document.getElementById("toast");

  let toastTimer = null;
  function toast(msg) {
    toastEl.textContent = msg;
    toastEl.classList.add("show");
    clearTimeout(toastTimer);
    toastTimer = setTimeout(() => {
      toastEl.classList.remove("show");
    }, 2200);
  }

  function escapeHtml(s) {
    if (s == null) return "";
    return String(s)
      .replace(/&/g, "&amp;")
      .replace(/</g, "&lt;")
      .replace(/>/g, "&gt;")
      .replace(/"/g, "&quot;")
      .replace(/'/g, "&#39;");
  }

  function fetchBugs() {
    const params = new URLSearchParams();
    const status = statusFilter.value;
    const q = searchInput.value.trim();
    if (status) params.set("status", status);
    if (q) params.set("q", q);
    const url = "/api/bugs" + (params.toString() ? "?" + params.toString() : "");
    return fetch(url)
      .then((r) => r.json())
      .then((data) => {
        renderList(Array.isArray(data) ? data : []);
      })
      .catch((err) => {
        console.error(err);
        toast("加载失败");
      });
  }

  function renderList(bugs) {
    listEl.innerHTML = "";
    if (!bugs.length) {
      emptyEl.style.display = "block";
      return;
    }
    emptyEl.style.display = "none";
    const frag = document.createDocumentFragment();
    bugs.forEach((b) => frag.appendChild(renderItem(b)));
    listEl.appendChild(frag);
  }

  function renderItem(b) {
    const el = document.createElement("div");
    el.className = "bug-item";
    el.dataset.id = b.id;

    const header = document.createElement("div");
    header.className = "bug-header";
    const title = document.createElement("h3");
    title.className = "bug-title";
    title.innerHTML = `<span class="bug-id">#${b.id}</span>${escapeHtml(b.title)}`;
    header.appendChild(title);

    const tags = document.createElement("div");
    tags.style.display = "flex";
    tags.style.gap = "6px";
    const sev = document.createElement("span");
    sev.className = `tag tag-severity-${b.severity}`;
    sev.textContent = severityMap[b.severity] || b.severity;
    const st = document.createElement("span");
    st.className = `tag tag-status-${b.status}`;
    st.textContent = statusMap[b.status] || b.status;
    tags.appendChild(sev);
    tags.appendChild(st);
    header.appendChild(tags);
    el.appendChild(header);

    const meta = document.createElement("div");
    meta.className = "bug-meta";
    meta.innerHTML = `<span>创建: ${escapeHtml(b.created_at || "")}</span><span>更新: ${escapeHtml(b.updated_at || "")}</span>`;
    el.appendChild(meta);

    if (b.description) {
      const desc = document.createElement("div");
      desc.className = "bug-desc";
      desc.textContent = b.description;
      el.appendChild(desc);
    }

    const actions = document.createElement("div");
    actions.className = "bug-actions";

    const label = document.createElement("span");
    label.textContent = "状态:";
    actions.appendChild(label);

    const sel = document.createElement("select");
    for (const k of Object.keys(statusMap)) {
      const opt = document.createElement("option");
      opt.value = k;
      opt.textContent = statusMap[k];
      if (k === b.status) opt.selected = true;
      sel.appendChild(opt);
    }
    sel.addEventListener("change", () => {
      updateStatus(b.id, sel.value);
    });
    actions.appendChild(sel);

    const delBtn = document.createElement("button");
    delBtn.className = "btn-delete";
    delBtn.textContent = "删除";
    delBtn.addEventListener("click", () => {
      if (confirm(`确定删除 Bug #${b.id}?`)) {
        deleteBug(b.id);
      }
    });
    actions.appendChild(delBtn);

    el.appendChild(actions);
    return el;
  }

  function updateStatus(id, status) {
    fetch(`/api/bugs/${id}`, {
      method: "PUT",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ status }),
    })
      .then((r) => r.json())
      .then(() => {
        toast("状态已更新");
        fetchBugs();
      })
      .catch(() => toast("更新失败"));
  }

  function deleteBug(id) {
    fetch(`/api/bugs/${id}`, { method: "DELETE" })
      .then((r) => r.json())
      .then(() => {
        toast("已删除");
        fetchBugs();
      })
      .catch(() => toast("删除失败"));
  }

  form.addEventListener("submit", (e) => {
    e.preventDefault();
    const data = {
      title: form.title.value.trim(),
      description: form.description.value.trim(),
      severity: form.severity.value,
      status: form.status.value,
    };
    if (!data.title) {
      toast("请填写标题");
      return;
    }
    fetch("/api/bugs", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(data),
    })
      .then((r) => r.json())
      .then(() => {
        form.reset();
        form.severity.value = "medium";
        form.status.value = "pending";
        toast("提交成功");
        fetchBugs();
      })
      .catch(() => toast("提交失败"));
  });

  let searchTimer = null;
  searchInput.addEventListener("input", () => {
    clearTimeout(searchTimer);
    searchTimer = setTimeout(fetchBugs, 300);
  });
  statusFilter.addEventListener("change", fetchBugs);
  refreshBtn.addEventListener("click", fetchBugs);

  fetchBugs();
})();
