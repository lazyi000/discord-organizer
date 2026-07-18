var state = {
    token: null,
    username: null,
    guilds: [],
    allGuilds: [],
    folders: [],
    selectedGuilds: new Set(),
    activeFolderId: null,
    activeTagFilter: null,
    allTags: [],
};

function $(id) { return document.getElementById(id); }

function showScreen(name) {
    document.querySelectorAll('.screen').forEach(function(s) { s.classList.remove('active'); });
    $(name + '-screen').classList.add('active');
}

function showToast(message, type) {
    if (type === void 0) type = 'info';
    var container = $('toast-container');
    var toast = document.createElement('div');
    toast.className = 'toast ' + type;
    toast.textContent = message;
    container.appendChild(toast);
    setTimeout(function () {
        toast.classList.add('hiding');
        setTimeout(function () { toast.remove(); }, 300);
    }, 3500);
}

function showConfirm(title, message, onConfirm) {
    var overlay = document.createElement('div');
    overlay.className = 'modal-overlay';
    overlay.innerHTML =
        '<div class="modal">' +
        '<h2>' + title + '</h2>' +
        '<p>' + message + '</p>' +
        '<div class="modal-actions">' +
        '<button class="btn btn-secondary" id="modal-cancel">Cancelar</button>' +
        '<button class="btn btn-danger" id="modal-confirm">Confirmar</button>' +
        '</div>' +
        '</div>';
    document.body.appendChild(overlay);

    overlay.querySelector('#modal-cancel').onclick = function () { overlay.remove(); };
    overlay.querySelector('#modal-confirm').onclick = function () {
        overlay.remove();
        onConfirm();
    };
    overlay.onclick = function (e) {
        if (e.target === overlay) overlay.remove();
    };
}

function api(path, options) {
    if (options === void 0) options = {};
    var headers = options.headers || {};
    if (state.token) {
        headers['X-Discord-Token'] = state.token;
    }
    if (options.body && typeof options.body === 'object') {
        headers['Content-Type'] = 'application/json';
        options.body = JSON.stringify(options.body);
    }
    return fetch(path, Object.assign({}, options, { headers: headers })).then(function (r) { return r.json(); });
}

function extractToken() {
    var btn = $('btn-extract');
    btn.disabled = true;
    btn.innerHTML = '<span class="spinner"></span> Procurando token...';

    api('/api/extract-token', { method: 'POST' })
        .then(function (data) {
            if (data.success && data.token) {
                state.token = data.token;
                verifyAndLoad();
            } else {
                showToast(data.error || 'Token nao encontrado', 'error');
            }
        })
        .catch(function () { return showToast('Erro ao extrair token', 'error'); })
        .finally(function () {
            btn.disabled = false;
            btn.innerHTML =
                '<svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">' +
                '<path d="M21 15v4a2 2 0 01-2 2H5a2 2 0 01-2-2v-4"/>' +
                '<polyline points="7,10 12,15 17,10"/>' +
                '<line x1="12" y1="15" x2="12" y2="3"/>' +
                '</svg> Auto-extrair token do Discord Desktop';
        });
}

function verifyToken() {
    var input = $('token-input');
    var tok = input.value.trim();
    if (!tok) { showToast('Digite o token', 'error'); return; }
    if (tok.length < 50) { showToast('Token invalido', 'error'); return; }
    state.token = tok;
    verifyAndLoad();
}

function verifyAndLoad() {
    var btn = $('btn-verify');
    btn.disabled = true;
    btn.innerHTML = '<span class="spinner"></span> Conectando...';

    api('/api/verify', { method: 'POST', body: { token: state.token } })
        .then(function (data) {
            if (data.success) {
                state.username = data.username;
                showScreen('main');
                loadGuilds();
                loadFolders();
                loadAllTags();
            } else {
                state.token = null;
                showToast(data.error || 'Token invalido', 'error');
            }
        })
        .catch(function () { return showToast('Erro ao verificar token', 'error'); })
        .finally(function () { btn.disabled = false; btn.textContent = 'Conectar'; });
}

function loadGuilds() {
    var container = $('guild-list');
    container.innerHTML = '<div class="loading">Carregando servidores...</div>';

    var url = '/api/guilds';
    if (state.activeTagFilter) {
        url += '?tag=' + encodeURIComponent(state.activeTagFilter);
    }

    api(url)
        .then(function (data) {
            if (data.success) {
                state.guilds = data.guilds || [];
                if (!state.activeTagFilter) {
                    state.allGuilds = data.guilds || [];
                }
                renderGuilds();
                renderTagFilters();
                updateUI();
            } else {
                container.innerHTML = '<div class="empty">' + (data.error || 'Erro ao carregar servidores') + '</div>';
            }
        })
        .catch(function () {
            container.innerHTML = '<div class="empty">Erro de conexao</div>';
        });
}

function loadFolders() {
    api('/api/folders')
        .then(function (data) {
            if (data.success) {
                state.folders = data.folders || [];
                renderFolders();
            }
        })
        .catch(function () {});
}

function loadAllTags() {
    api('/api/tags/all')
        .then(function (data) {
            if (data.success) {
                state.allTags = data.tags || [];
                renderTagFilters();
            }
        })
        .catch(function () {});
}

function renderTagFilters() {
    var container = $('tag-filter-list');
    if (!container) return;

    var source = state.allGuilds.length > 0 ? state.allGuilds : state.guilds;

    var tagCounts = {};
    source.forEach(function (g) {
        (g.tags || []).forEach(function (t) {
            tagCounts[t] = (tagCounts[t] || 0) + 1;
        });
    });

    var tags = Object.keys(tagCounts).sort();

    if (tags.length === 0) {
        container.innerHTML = '<span style="font-size:0.75rem;color:var(--text-muted)">Nenhuma tag. Use "Auto-detectar" ou adicione tags na barra lateral.</span>';
        $('tag-filter-bar').style.display = 'none';
        return;
    }

    container.innerHTML = tags.map(function (tag) {
        var isActive = state.activeTagFilter === tag;
        return '<button class="tag-filter-btn' + (isActive ? ' active' : '') + '" data-tag="' + tag + '">' +
            tag + ' <span class="count">' + tagCounts[tag] + '</span>' +
            '</button>';
    }).join('');

    container.querySelectorAll('.tag-filter-btn').forEach(function (btn) {
        btn.addEventListener('click', function () {
            var tag = btn.dataset.tag;
            if (state.activeTagFilter === tag) {
                state.activeTagFilter = null;
            } else {
                state.activeTagFilter = tag;
            }
            loadGuilds();
        });
    });

    $('tag-filter-bar').style.display = 'flex';
}

function renderGuilds() {
    var container = $('guild-list');
    var query = ($('search-input').value || '').toLowerCase();

    var filtered = state.guilds;
    if (query) {
        filtered = state.guilds.filter(function (g) { return g.name.toLowerCase().includes(query); });
    }

    if (filtered.length === 0) {
        container.innerHTML = '<div class="empty">Nenhum servidor encontrado</div>';
        return;
    }

    var html = '<div class="guild-list-header">' +
        '<div style="width:18px;flex-shrink:0"></div>' +
        '<div style="width:40px"></div>' +
        '<span>Servidor</span>' +
        '</div>';

    filtered.forEach(function (guild) {
        var isSelected = state.selectedGuilds.has(guild.id);
        var initial = guild.name.charAt(0).toUpperCase();
        var iconHTML = guild.icon
            ? '<img src="' + guild.icon + '" alt="" loading="lazy">'
            : '<div class="placeholder">' + initial + '</div>';

        var tagsHTML = '';
        if (guild.tags && guild.tags.length > 0) {
            tagsHTML = '<div class="guild-tags">' +
                guild.tags.map(function (t) {
                    return '<span class="guild-tag" data-guild-id="' + guild.id + '" data-tag="' + t + '">' + t + '</span>';
                }).join('') +
                '</div>';
        }

        html += '<div class="guild-item ' + (isSelected ? 'selected' : '') + '" data-guild-id="' + guild.id + '">' +
            '<input type="checkbox" ' + (isSelected ? 'checked' : '') + ' data-guild-id="' + guild.id + '">' +
            '<div class="guild-icon">' + iconHTML + '</div>' +
            '<span class="guild-name" title="' + guild.name + '">' + guild.name + '</span>' +
            tagsHTML +
            '</div>';
    });

    container.innerHTML = html;

    container.querySelectorAll('input[type="checkbox"]').forEach(function (cb) {
        cb.addEventListener('change', function () {
            var gid = cb.dataset.guildId;
            if (cb.checked) {
                state.selectedGuilds.add(gid);
            } else {
                state.selectedGuilds.delete(gid);
            }
            updateUI();
            var item = cb.closest('.guild-item');
            if (item) item.classList.toggle('selected', cb.checked);
        });
    });

    container.querySelectorAll('.guild-item').forEach(function (item) {
        item.addEventListener('click', function (e) {
            if (e.target.tagName === 'INPUT' || e.target.classList.contains('guild-tag')) return;
            var gid = item.dataset.guildId;
            if (state.selectedGuilds.has(gid)) {
                state.selectedGuilds.delete(gid);
            } else {
                state.selectedGuilds.add(gid);
            }
            var cb = item.querySelector('input[type="checkbox"]');
            if (cb) cb.checked = state.selectedGuilds.has(gid);
            item.classList.toggle('selected', state.selectedGuilds.has(gid));
            updateUI();
        });
    });

    container.querySelectorAll('.guild-tag').forEach(function (tagEl) {
        tagEl.addEventListener('click', function (e) {
            e.stopPropagation();
            var gid = tagEl.dataset.guildId;
            var tag = tagEl.dataset.tag;
            removeTagFromGuild(gid, tag);
        });
    });
}

function renderFolders() {
    var container = $('folders-list');
    if (state.folders.length === 0) {
        container.innerHTML = '<div style="font-size:0.8rem;color:var(--text-muted);padding:4px 0">Nenhuma pasta</div>';
        return;
    }

    container.innerHTML = state.folders.map(function (f) {
        var id = f.id || '';
        var isActive = state.activeFolderId === id;
        return '<div class="folder-item' + (isActive ? ' active' : '') + '" data-folder-id="' + id + '">' +
            '<span>' + (f.name || 'Sem nome') + '</span>' +
            '<span class="count">' + (f.guild_ids || []).length + '</span>' +
            '</div>';
    }).join('');

    container.querySelectorAll('.folder-item').forEach(function (item) {
        item.addEventListener('click', function () {
            var fid = item.dataset.folderId;
            state.activeFolderId = state.activeFolderId === fid ? null : fid;
            updateUI();
            renderFolders();
        });
    });
}

function updateUI() {
    var selectedCount = state.selectedGuilds.size;
    var total = state.guilds.length;

    $('guild-count').textContent = selectedCount + ' / ' + total + ' selecionados';

    $('btn-leave').disabled = selectedCount === 0;
    $('btn-leave').textContent = selectedCount > 0
        ? 'Sair dos selecionados (' + selectedCount + ')'
        : 'Sair selecionados';

    var selectAllBtn = $('btn-select-all');
    if (selectedCount === total && total > 0) {
        selectAllBtn.textContent = 'Desmarcar todos';
    } else {
        selectAllBtn.textContent = 'Selecionar todos';
    }

    var tagInput = $('tag-input');
    $('btn-add-tag').disabled = selectedCount === 0 || !tagInput.value.trim();
}

function selectAll() {
    var query = ($('search-input').value || '').toLowerCase();
    var filtered = state.guilds;
    if (query) {
        filtered = state.guilds.filter(function (g) { return g.name.toLowerCase().includes(query); });
    }

    var allSelected = state.selectedGuilds.size === filtered.length;
    if (allSelected) {
        filtered.forEach(function (g) { state.selectedGuilds.delete(g.id); });
    } else {
        filtered.forEach(function (g) { state.selectedGuilds.add(g.id); });
    }
    renderGuilds();
    updateUI();
}

function leaveSelected() {
    if (state.selectedGuilds.size === 0) return;

    var ids = Array.from(state.selectedGuilds);
    var names = ids.map(function (id) {
        var g = state.guilds.find(function (g1) { return g1.id === id; });
        return g ? g.name : id;
    });

    showConfirm(
        'Sair de ' + ids.length + ' servidor(es)?',
        'Voce esta prestes a sair de: ' + names.slice(0, 5).join(', ') + (names.length > 5 ? ' e mais ' + (names.length - 5) : '') + '. Esta acao nao pode ser desfeita.',
        function () {
            var btn = $('btn-leave');
            btn.disabled = true;
            btn.innerHTML = '<span class="spinner"></span> Saindo...';

            api('/api/guilds/leave', { method: 'POST', body: { guild_ids: ids } })
                .then(function (data) {
                    if (data.done > 0) {
                        showToast('Saiu de ' + data.done + ' servidor(es) com sucesso', 'success');
                        state.guilds = state.guilds.filter(function (g) { return !ids.includes(g.id); });
                        ids.forEach(function (id) { state.selectedGuilds.delete(id); });
                        renderGuilds();
                        updateUI();
                        loadAllTags();
                    }
                    if (data.error) {
                        showToast(data.error, 'error');
                        if (data.failures && data.failures.length > 0) {
                            data.failures.forEach(function (f) { showToast(f, 'error'); });
                        }
                    }
                })
                .catch(function () { showToast('Erro ao sair dos servidores', 'error'); })
                .finally(function () { loadGuilds(); });
        }
    );
}

function addToFolder() {
    var folderId = state.activeFolderId || 'new';
    var folderName = $('new-folder-name').value.trim();

    if (folderId === 'new' && !folderName) { showToast('Digite um nome para a nova pasta', 'error'); return; }

    var ids = Array.from(state.selectedGuilds);
    if (ids.length === 0) { showToast('Selecione pelo menos um servidor', 'error'); return; }

    var btn = $('btn-create-folder');
    var orig = btn.innerHTML;
    btn.disabled = true;
    btn.innerHTML = '<span class="spinner"></span>';

    api('/api/folders/add', { method: 'POST', body: { folder_id: folderId, folder_name: folderName, guild_ids: ids } })
        .then(function (data) {
            if (data.success) {
                showToast('Servidores adicionados a pasta com sucesso', 'success');
                state.selectedGuilds.clear();
                $('new-folder-name').value = '';
                state.activeFolderId = null;
                loadFolders();
                loadGuilds();
            } else {
                showToast(data.error || 'Erro ao adicionar a pasta', 'error');
            }
        })
        .catch(function () { showToast('Erro ao adicionar a pasta', 'error'); })
        .finally(function () { btn.disabled = false; btn.innerHTML = orig; updateUI(); });
}

function addTagToSelected() {
    var tagInput = $('tag-input');
    var tag = tagInput.value.trim();
    if (!tag) return;
    if (state.selectedGuilds.size === 0) {
        showToast('Selecione pelo menos um servidor para adicionar tag', 'error');
        return;
    }

    var ids = Array.from(state.selectedGuilds);
    var done = 0;
    var failed = 0;

    ids.forEach(function (gid) {
        api('/api/tags', { method: 'PUT', body: {
            guild_id: gid,
            tags: unionTags(getGuildTags(gid), [tag])
        }})
            .then(function (data) {
                if (data.success) {
                    done++;
                    updateGuildTagsInState(gid, data.tags);
                } else {
                    failed++;
                }
                if (done + failed === ids.length) {
                    tagInput.value = '';
                    renderGuilds();
                    renderTagFilters();
                    updateUI();
                    loadAllTags();
                    if (done > 0) {
                        showToast("Tag '" + tag + "' adicionada a " + done + ' servidor(es)', 'success');
                    } else {
                        showToast('Falha ao adicionar tag', 'error');
                    }
                }
            })
            .catch(function () { failed++; });
    });
}

function removeTagFromGuild(guildId, tag) {
    var currentTags = getGuildTags(guildId);
    var newTags = currentTags.filter(function (t) { return t !== tag; });

    api('/api/tags', { method: 'PUT', body: { guild_id: guildId, tags: newTags } })
        .then(function (data) {
            if (data.success) {
                updateGuildTagsInState(guildId, data.tags);
                renderGuilds();
                renderTagFilters();
                loadAllTags();
                showToast('Tag removida', 'success');
            }
        })
        .catch(function () { showToast('Erro ao remover tag', 'error'); });
}

function getGuildTags(guildId) {
    var g = state.guilds.find(function (g1) { return g1.id === guildId; });
    return g && g.tags ? g.tags.slice() : [];
}

function updateGuildTagsInState(guildId, tags) {
    [state.guilds, state.allGuilds].forEach(function (list) {
        var g = list.find(function (g1) { return g1.id === guildId; });
        if (g) g.tags = tags || [];
    });
}

function unionTags(a, b) {
    var seen = {};
    var result = [];
    a.concat(b).forEach(function (t) {
        if (!seen[t]) { seen[t] = true; result.push(t); }
    });
    return result;
}

function logout() {
    state.token = null;
    state.username = null;
    state.guilds = [];
    state.allGuilds = [];
    state.folders = [];
    state.selectedGuilds.clear();
    state.activeFolderId = null;
    state.activeTagFilter = null;
    state.allTags = [];
    $('token-input').value = '';
    showScreen('auth');
}

document.addEventListener('DOMContentLoaded', function () {
    $('btn-extract').addEventListener('click', extractToken);
    $('btn-verify').addEventListener('click', verifyToken);
    $('token-input').addEventListener('keydown', function (e) { if (e.key === 'Enter') verifyToken(); });

    $('btn-select-all').addEventListener('click', selectAll);
    $('btn-leave').addEventListener('click', leaveSelected);
    $('btn-logout').addEventListener('click', logout);
    $('btn-create-folder').addEventListener('click', addToFolder);

    $('search-input').addEventListener('input', function () { renderGuilds(); updateUI(); });

    $('new-folder-name').addEventListener('input', function () {
        $('btn-create-folder').disabled = this.value.trim() === '' && state.selectedGuilds.size === 0;
    });
    $('new-folder-name').addEventListener('keydown', function (e) { if (e.key === 'Enter') addToFolder(); });

    $('btn-add-tag').addEventListener('click', addTagToSelected);
    $('tag-input').addEventListener('keydown', function (e) { if (e.key === 'Enter') addTagToSelected(); });
    $('tag-input').addEventListener('input', function () {
        $('btn-add-tag').disabled = state.selectedGuilds.size === 0 || !this.value.trim();
    });

    document.querySelectorAll('.tag-sug').forEach(function (btn) {
        btn.addEventListener('click', function () {
            $('tag-input').value = btn.dataset.tag;
            $('btn-add-tag').disabled = state.selectedGuilds.size === 0;
            addTagToSelected();
        });
    });

    $('tag-filter-bar').style.display = 'none';

    document.getElementById('btn-auto-detect').addEventListener('click', autoDetectTags);

    extractToken();
});

function autoDetectTags() {
    var btn = $('btn-auto-detect');
    btn.disabled = true;
    var originalHTML = btn.innerHTML;
    btn.innerHTML = '<span class="spinner"></span> Detectando...';

    api('/api/tags/auto', { method: 'POST' })
        .then(function (data) {
            if (data.success) {
                showToast('Tags auto-detectadas com sucesso!', 'success');
                loadAllTags();
                loadGuilds();
                if (data.tags && data.tags.length > 0) {
                    renderTagFilters();
                }
            } else {
                showToast(data.error || 'Erro ao auto-detectar tags', 'error');
            }
        })
        .catch(function () { showToast('Erro ao auto-detectar tags', 'error'); })
        .finally(function () {
            btn.disabled = false;
            btn.innerHTML = originalHTML;
        });
}
