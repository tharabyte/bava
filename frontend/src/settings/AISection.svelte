<script lang="ts">
  /**
   * Settings ▸ AI: whether the AI may edit pages, and the user's own agent
   * (allowed or not, the address and the connection code with Copy and New
   * code, how many are connected, the port), and a model on this computer
   * (the app, its address, Connect, the model and its room).
   *
   * Presentational. The caller holds the values and applies changes.
   */
  import NumberField from '../components/NumberField.svelte';
  import Toggle from '../components/Toggle.svelte';
  import ToolIcon from '../components/ToolIcon.svelte';
  import Tooltip from '../components/Tooltip.svelte';
  import { t } from '../i18n/t';
  import type { AgentStatus } from '../ai/agent-status.svelte';
  import Select from '../components/Select.svelte';
  import Combobox from '../components/Combobox.svelte';
  import { LOCAL_APPS, type LocalApp, type LocalSettings, type LocalState, type RoomFrom } from './local-model.svelte';
  import type { OnlineModel, OnlineModels } from './online-models.svelte';
  import { messages, type MessageKey } from '../i18n/messages';
  import { IDLE_CHOICES, WAIT_CHOICES, choicesWith, idleLabel, waitLabel } from './limits-choices';

  type Props = {
    allowEdits: boolean;
    allowAgents: boolean;
    port: number;
    /** Minutes an agent may make no call before it is let go; 0, never. */
    idleMinutes: number;
    /** Seconds a question to a model app or service waits. */
    waitSeconds: number;
    status: AgentStatus;
    onAllowEditsChange: (on: boolean) => void;
    onAllowAgentsChange: (on: boolean) => void;
    onPortChange: (port: number) => void;
    onIdleChange: (minutes: number) => void;
    onWaitChange: (seconds: number) => void;
    onNewCode: () => void;
    onCopy: (text: string) => void;
    local: LocalSettings;
    localState: LocalState;
    models: string[];
    localProblem: string;
    roomFrom: RoomFrom;
    onPickApp: (app: LocalApp) => void;
    onAddress: (address: string) => void;
    onConnect: () => void;
    onChooseModel: (model: string) => void;
    onRoom: (room: number) => void;
    /** Online models: those added (no keys), and the add form's state. */
    onlineModels: OnlineModel[];
    online: OnlineModels;
    onWithdraw: () => void;
  };

  let {
    allowEdits,
    allowAgents,
    port,
    idleMinutes,
    waitSeconds,
    status,
    onAllowEditsChange,
    onAllowAgentsChange,
    onPortChange,
    onIdleChange,
    onWaitChange,
    onNewCode,
    onCopy,
    local,
    localState,
    models,
    localProblem,
    roomFrom,
    onPickApp,
    onAddress,
    onConnect,
    onChooseModel,
    onRoom,
    onlineModels,
    online,
    onWithdraw,
  }: Props = $props();

  const serviceName = (id: string) => online.services.find((s) => s.id === id)?.name ?? id;
  const problemText = (code: string) => {
    const key = `ai.error.${code}`;
    return Object.hasOwn(messages, key) ? t(key as MessageKey) : code;
  };

  const appName = (app: string) => (app === 'ollama' || app === 'lmstudio' || app === 'other' ? t(`settings.ai.local.app.${app}`) : '');
  const apps = LOCAL_APPS.map((app) => ({ value: app as string, label: appName(app) }));
  const modelOptions = $derived(
    (models.length > 0 ? models : local.localModel ? [local.localModel] : []).map((m) => ({ value: m, label: m })),
  );
  const localStatus = $derived(
    localState === 'connected'
      ? models.length === 1
        ? t('settings.ai.local.connected.one')
        : t('settings.ai.local.connected').replace('{count}', String(models.length))
      : t('settings.ai.local.notConnected'),
  );
  const roomLine = $derived(
    roomFrom === 'you'
      ? t('settings.ai.local.room.you')
      : roomFrom === 'app'
        ? t('settings.ai.local.room.app').replaceAll('{app}', appName(local.localApp))
        : roomFrom === 'default'
          ? t('settings.ai.local.room.default')
          : '',
  );

  const problem = $derived(
    status.problem === 'portInUse'
      ? t('settings.ai.portInUse').replace('{port}', String(port))
      : status.problem
        ? t('settings.ai.startFailed')
        : '',
  );
  const connected = $derived(
    status.connected > 0 ? t('settings.ai.connected').replace('{count}', String(status.connected)) : t('settings.ai.connected.none'),
  );
</script>

<section class="section" data-ai-settings>
  <h3 class="heading">{t('settings.ai.editing')}</h3>
  <div data-allow-edits>
    <Toggle variant="row" label={t('settings.ai.allowEdits')} checked={allowEdits} onChange={onAllowEditsChange} />
  </div>
  <p class="hint">{t('settings.ai.allowEdits.hint')}</p>

  <h3 class="heading spaced">
    <span>{t('settings.ai.agent')}</span>
    {#if status.on}
      <span class="status" data-connected={status.connected > 0 || undefined}><span class="dot" aria-hidden="true"></span>{connected}</span>
    {/if}
  </h3>
  <p class="hint">{t('settings.ai.agent.hint')}</p>
  <div data-allow-agents>
    <Toggle variant="row" label={t('settings.ai.allowAgents')} checked={allowAgents} onChange={onAllowAgentsChange} />
  </div>
  <div class="kv">
    <span class="k">{t('settings.ai.port')}</span>
    <span class="port">
      <NumberField label={t('settings.ai.port')} value={port} min={1024} step={1} onValueChange={(next) => next >= 1024 && next <= 65535 && next !== port && onPortChange(next)} />
    </span>
    <span></span>
    {#if status.on}
      <span class="k">{t('settings.ai.address')}</span>
      <span class="v" data-agent-address>{status.address}</span>
      <Tooltip label={t('settings.ai.copyAddress')} class="bava-icon-button" aria-label={t('settings.ai.copyAddress')} onclick={() => onCopy(status.address)}>
        <ToolIcon id="copy" size="sm" />
      </Tooltip>
      <span class="k">{t('settings.ai.code')}</span>
      <span class="v" data-agent-code>{status.code}</span>
      <span class="actions">
        <Tooltip label={t('settings.ai.copyCode')} class="bava-icon-button" aria-label={t('settings.ai.copyCode')} onclick={() => onCopy(status.code)}>
          <ToolIcon id="copy" size="sm" />
        </Tooltip>
        <Tooltip label={t('settings.ai.newCode')} class="bava-icon-button" aria-label={t('settings.ai.newCode')} onclick={onNewCode}>
          <ToolIcon id="refresh" size="sm" />
        </Tooltip>
      </span>
    {/if}
    <span class="k">{t('settings.ai.idle')}</span>
    <span class="pick" data-agent-idle>
      <Select
        label={t('settings.ai.idle')}
        value={String(idleMinutes)}
        options={choicesWith(IDLE_CHOICES, idleMinutes).map((m) => ({ value: String(m), label: idleLabel(m) }))}
        onValueChange={(m) => m && Number(m) !== idleMinutes && onIdleChange(Number(m))}
      />
    </span>
    <span></span>
  </div>
  <p class="hint">{t('settings.ai.idle.hint')}</p>
  {#if problem}<p class="hint problem" role="alert">{problem}</p>{/if}
  {#if status.on}
    <p class="hint">{t('settings.ai.connect.hint')}</p>
    {#if !status.codeKept}<p class="hint">{t('settings.ai.codeNotKept')}</p>{/if}
  {/if}

  <h3 class="heading spaced">
    <span>{t('settings.ai.local')}</span>
    {#if local.localApp}
      <span class="status" data-connected={localState === 'connected' || undefined} data-local-status>
        <span class="dot" aria-hidden="true"></span>{localStatus}
      </span>
    {/if}
  </h3>
  <p class="hint">{t('settings.ai.local.hint')}</p>
  <div class="kv" data-local-model>
    <span class="k">{t('settings.ai.local.app')}</span>
    <span class="pick">
      <Select
        label={t('settings.ai.local.app')}
        value={local.localApp}
        options={local.localApp ? apps : [{ value: '', label: t('settings.ai.local.app.none') }, ...apps]}
        onValueChange={(app) => app && onPickApp(app as LocalApp)}
      />
    </span>
    <span></span>
    {#if local.localApp}
      <span class="k">{t('settings.ai.local.address')}</span>
      <input
        class="field"
        data-local-address
        type="text"
        spellcheck="false"
        value={local.localAddress}
        placeholder={t('settings.ai.local.address.other')}
        aria-label={t('settings.ai.local.address')}
        onchange={(event) => onAddress((event.currentTarget as HTMLInputElement).value)}
      />
      <button
        type="button"
        class="bava-button"
        class:primary={localState !== 'connected'}
        data-local-connect
        disabled={localState === 'connecting' || local.localAddress.trim() === ''}
        onclick={onConnect}>{localState === 'connecting' ? t('settings.ai.local.connecting') : t('settings.ai.local.connect')}</button
      >
      {#if modelOptions.length > 0}
        <span class="k">{t('settings.ai.local.model')}</span>
        <span class="pick">
          <Select label={t('settings.ai.local.model')} value={local.localModel} options={modelOptions} onValueChange={(m) => onChooseModel(m)} />
        </span>
        <span></span>
        <span class="k">{t('settings.ai.local.room')}</span>
        <span class="room">
          <NumberField label={t('settings.ai.local.room')} value={local.localRoom} min={256} step={1024} onValueChange={(next) => next >= 256 && next !== local.localRoom && onRoom(next)} />
          <span class="unit">{t('settings.ai.local.tokens')}</span>
        </span>
        <span></span>
      {/if}
    {/if}
  </div>
  {#if local.localApp && localState !== 'connected' && localState !== 'failed' && modelOptions.length === 0}
    <p class="hint">
      {local.localApp === 'other' ? t('settings.ai.local.before.other') : t('settings.ai.local.before').replace('{app}', appName(local.localApp))}
    </p>
  {/if}
  {#if localState === 'connected' && models.length === 0}<p class="hint">{t('settings.ai.local.noModels')}</p>{/if}
  {#if roomLine && modelOptions.length > 0}<p class="hint" data-room-from={roomFrom}>{roomLine}</p>{/if}
  {#if localProblem}<p class="hint problem" role="alert">{localProblem}</p>{/if}

  <h3 class="heading spaced"><span>{t('settings.ai.online')}</span></h3>
  {#if onlineModels.length === 0 && !online.adding && !online.editing}
    <p class="hint">{t('settings.ai.online.none')}</p>
  {/if}
  {#if onlineModels.length > 0}
    <ul class="online" data-online-models>
      {#each onlineModels as m (m.id)}
        <li class="online-row">
          <span class="name">{m.name}</span>
          <span class="what">{serviceName(m.service)} · {m.model}</span>
          {#if !online.editing}
          <button type="button" class="bava-button ghost" data-online-edit aria-label={t('settings.ai.online.edit.label').replace('{name}', m.name)} onclick={() => void online.startEditing(m.id)}>{t('settings.ai.online.edit')}</button>
          <button type="button" class="bava-button ghost" aria-label={t('settings.ai.online.remove.label').replace('{name}', m.name)} onclick={() => void online.remove(m.id)}>{t('settings.ai.online.remove')}</button>
          {/if}
        </li>
      {/each}
    </ul>
  {/if}
  {#if !online.adding && !online.editing}
    <div class="row">
      <button type="button" class="bava-button" data-online-add onclick={() => void online.startAdding()}><ToolIcon id="insert" size="sm" />{t('settings.ai.online.add')}</button>
      <span class="grow"></span>
      {#if onlineModels.length > 0}
        <button type="button" class="bava-button ghost" data-online-withdraw onclick={onWithdraw}>{t('settings.ai.online.withdraw')}</button>
      {/if}
    </div>
    {#if onlineModels.length > 0}<p class="hint">{t('settings.ai.online.agreed')}</p>{/if}
    {#if !online.kept}<p class="hint">{t('settings.ai.online.notKept')}</p>{/if}
    {#if online.keysLost}
      <p class="hint problem" role="alert" data-keys-lost>{t('settings.ai.online.keysLost')}</p>
      <div class="row">
        <button type="button" class="bava-button" data-forget-keys onclick={() => void online.forgetSavedKeys()}>{t('settings.ai.online.forgetKeys')}</button>
      </div>
    {/if}
    {#if online.problem}<p class="hint problem" role="alert" data-online-problem={online.problem}>{problemText(online.problem)}</p>{/if}
  {:else}
    {@const form = online.form}
    {@const editing = online.editing !== ''}
    <div class="form" data-online-form data-editing={editing ? '' : undefined}>
      <div class="form-title">{editing ? t('settings.ai.online.edit.title').replace('{name}', onlineModels.find((m) => m.id === online.editing)?.name ?? '') : t('settings.ai.online.form')}</div>
      <div class="grid">
        <div class="ofield">
          <span>{t('settings.ai.online.service')}</span>
          {#if editing}
            <span class="oinput fixed" data-online-service>{serviceName(form.service)}</span>
          {:else}
          <Select
            label={t('settings.ai.online.service')}
            value={form.service}
            options={form.service ? online.services.map((s) => ({ value: s.id, label: s.name })) : [{ value: '', label: t('settings.ai.online.service.choose') }, ...online.services.map((s) => ({ value: s.id, label: s.name }))]}
            onValueChange={(id) => id && form.pickService(id)}
          />
          {/if}
        </div>
        <div class="ofield">
          <span>{t('settings.ai.online.name')}</span>
          <input class="oinput" type="text" data-online-name aria-label={t('settings.ai.online.name')} value={form.name} oninput={(e) => (form.name = (e.currentTarget as HTMLInputElement).value)} />
        </div>
        {#if form.service}
          <div class="ofield wide">
            <span>{t('settings.ai.online.address')}</span>
            {#if editing}
              <span class="oinput mono fixed">{form.address}</span>
            {:else}
              <input class="oinput mono" type="text" spellcheck="false" data-online-address aria-label={t('settings.ai.online.address')} value={form.address} onchange={(e) => (form.address = (e.currentTarget as HTMLInputElement).value)} />
            {/if}
          </div>
          <!-- Agreed before the key is checked: nothing reaches the service before. -->
          {#if form.needsConsent && !editing}
            <div class="consent wide" data-consent>
              <strong>{t('settings.ai.consent.title')}</strong>
              <p>{t('settings.ai.consent.p1')}</p>
              <p>{t('settings.ai.consent.p2')}</p>
              <p>{t('settings.ai.consent.p3')}</p>
              <label class="agree"><input type="checkbox" data-consent-box checked={form.agreed} onchange={(e) => (form.agreed = (e.currentTarget as HTMLInputElement).checked)} />{t('settings.ai.consent.box')}</label>
            </div>
          {/if}
          {#if !editing}
          <div class="ofield wide">
            <span>{t('settings.ai.online.key')}</span>
            <span class="with">
              <input class="oinput mono" type="password" autocomplete="off" spellcheck="false" data-online-key aria-label={t('settings.ai.online.key')} value={form.key} oninput={(e) => (form.key = (e.currentTarget as HTMLInputElement).value)} />
              <button type="button" class="bava-button" data-online-check disabled={!form.canCheck} onclick={() => void form.check()}>{form.checking ? t('settings.ai.online.checking') : t('settings.ai.online.check')}</button>
            </span>
          </div>
          {/if}
          <div class="ofield wide" data-online-model>
            <span>{t('settings.ai.online.model')}</span>
            {#if form.models.length > 0}
              <Combobox label={t('settings.ai.online.model')} value={form.model} options={form.models.map((m) => ({ value: m, label: m }))} onValueChange={(m) => (form.model = m)} />
            {:else}
              <span class="oinput placeholder">{editing && form.checking ? t('settings.ai.online.checking') : t('settings.ai.online.model.after')}</span>
            {/if}
          </div>
        {/if}
      </div>
      {#if editing}
        <p class="hint">{t('settings.ai.online.hint.edit')}</p>
      {:else if form.service}
        <p class="hint">{form.service === 'other' ? t('settings.ai.online.hint.other') : t('settings.ai.online.hint').replace('{service}', serviceName(form.service))}</p>
      {/if}
      {#if form.problem}<p class="hint problem" role="alert" data-online-problem={form.problem}>{problemText(form.problem)}</p>{/if}
      {#if online.problem}<p class="hint problem" role="alert">{problemText(online.problem)}</p>{/if}
      <div class="row end">
        <button type="button" class="bava-button ghost" onclick={() => online.cancel()}>{t('settings.ai.online.cancel')}</button>
        {#if editing}
          <button type="button" class="bava-button primary" data-online-save disabled={!online.canSave} onclick={() => void online.save()}>{t('settings.ai.online.save')}</button>
        {:else}
          <button type="button" class="bava-button primary" data-online-confirm disabled={!form.canAdd} onclick={() => void online.add()}>{t('settings.ai.online.confirm')}</button>
        {/if}
      </div>
    </div>
  {/if}

  <h3 class="heading spaced"><span>{t('settings.ai.wait')}</span></h3>
  <div class="kv">
    <span class="k">{t('settings.ai.wait.label')}</span>
    <span class="pick" data-model-wait>
      <Select
        label={t('settings.ai.wait.label')}
        value={String(waitSeconds)}
        options={choicesWith(WAIT_CHOICES, waitSeconds).map((s) => ({ value: String(s), label: waitLabel(s) }))}
        onValueChange={(s) => s && Number(s) !== waitSeconds && onWaitChange(Number(s))}
      />
    </span>
    <span></span>
  </div>
  <p class="hint">{t('settings.ai.wait.hint')}</p>
</section>

<style>
  .section {
    display: flex;
    flex-direction: column;
    gap: var(--space-2);
    min-width: 0;
  }

  .heading {
    display: flex;
    align-items: center;
    justify-content: space-between;
    margin: 0;
    font-size: var(--text-label);
    font-weight: var(--weight-semibold);
    font-family: var(--font-label);
    letter-spacing: var(--tracking-label);
    text-transform: uppercase;
    color: var(--color-text-muted);
  }

  .spaced {
    margin-top: var(--space-4);
    padding-top: var(--space-4);
    border-top: var(--border-width) solid var(--color-border-subtle);
  }

  .hint {
    margin: 0;
    max-width: 52ch;
    font-size: var(--text-meta);
    line-height: var(--leading-normal);
    color: var(--color-text-muted);
  }

  .problem {
    color: var(--color-danger);
  }

  .status {
    display: inline-flex;
    align-items: center;
    gap: var(--space-2);
    font-family: var(--font-ui);
    font-size: var(--text-meta);
    font-weight: var(--weight-regular);
    letter-spacing: normal;
    text-transform: none;
    color: var(--color-text-secondary);
  }

  .dot {
    width: var(--space-2);
    height: var(--space-2);
    border-radius: 50%;
    background: var(--color-text-faint);
  }

  .status[data-connected] .dot {
    background: var(--color-ok);
  }

  .kv {
    display: grid;
    grid-template-columns: max-content minmax(0, 1fr) auto;
    gap: var(--space-2) var(--space-3);
    align-items: center;
    font-size: var(--text-meta);
  }

  .k {
    color: var(--color-text-muted);
  }

  .v {
    overflow: hidden;
    padding: var(--space-1) var(--space-2);
    border: var(--border-width) solid var(--color-border-subtle);
    border-radius: var(--radius-md);
    background: var(--color-surface-sunken);
    font-family: var(--font-data);
    font-size: var(--text-mono-status);
    color: var(--color-text-primary);
    white-space: nowrap;
    text-overflow: ellipsis;
    user-select: text;
  }

  .port {
    justify-self: start;
    inline-size: calc(var(--space-6) * 4);
  }

  .actions {
    display: flex;
    gap: var(--space-1);
  }

  .pick {
    min-width: 0;
  }

  .field {
    min-width: 0;
    height: var(--size-field);
    padding: 0 var(--space-2);
    box-sizing: border-box;
    border: var(--border-width) solid var(--color-border-strong);
    border-radius: var(--radius-md);
    background: var(--color-surface);
    font-family: var(--font-data);
    font-size: var(--text-mono-status);
    color: var(--color-text-primary);
  }

  .room {
    display: inline-flex;
    align-items: center;
    gap: var(--space-2);
    inline-size: calc(var(--space-6) * 6);
  }

  .unit {
    color: var(--color-text-muted);
  }

  .online {
    display: flex;
    flex-direction: column;
    margin: 0;
    padding: 0;
    overflow: hidden;
    border: var(--border-width) solid var(--color-border-subtle);
    border-radius: var(--radius-md);
    list-style: none;
  }

  .online-row {
    display: flex;
    align-items: center;
    gap: var(--space-3);
    min-height: var(--space-9);
    padding: var(--space-1) var(--space-1) var(--space-1) var(--space-3);
    border-bottom: var(--border-width) solid var(--color-border-hairline);
    font-size: var(--text-meta);
  }

  .online-row:last-child {
    border-bottom: 0;
  }

  .online-row .name {
    color: var(--color-text-primary);
    white-space: nowrap;
  }

  .online-row .what {
    flex: 1;
    min-width: 0;
    overflow: hidden;
    font-family: var(--font-data);
    font-size: var(--text-mono-status);
    color: var(--color-text-muted);
    white-space: nowrap;
    text-overflow: ellipsis;
  }

  .row {
    display: flex;
    align-items: center;
    gap: var(--space-2);
  }

  .row.end {
    justify-content: flex-end;
  }

  .grow {
    flex: 1;
  }

  .form {
    display: flex;
    flex-direction: column;
    gap: var(--space-3);
    padding: var(--space-3);
    border: var(--border-width) solid var(--color-border-subtle);
    border-radius: var(--radius-lg);
  }

  .form-title {
    font-weight: var(--weight-semibold);
    color: var(--color-text-primary);
  }

  .grid {
    display: grid;
    grid-template-columns: minmax(0, 1fr) minmax(0, 1fr);
    gap: var(--space-3);
  }

  .ofield {
    display: flex;
    flex-direction: column;
    gap: var(--space-1);
    min-width: 0;
    font-size: var(--text-meta);
    color: var(--color-text-muted);
  }

  .ofield.wide,
  .consent.wide {
    grid-column: 1 / -1;
  }

  .with {
    display: flex;
    gap: var(--space-2);
  }

  .with .oinput {
    flex: 1;
  }

  .oinput {
    display: flex;
    align-items: center;
    min-width: 0;
    height: var(--size-field);
    padding: 0 var(--space-2);
    box-sizing: border-box;
    border: var(--border-width) solid var(--color-border-strong);
    border-radius: var(--radius-md);
    background: var(--color-surface);
    font: inherit;
    font-size: var(--text-control);
    color: var(--color-text-primary);
  }

  .oinput.mono {
    font-family: var(--font-data);
    font-size: var(--text-mono-status);
  }

  /* What editing keeps as it is: shown, not a field. */
  .oinput.fixed {
    background: var(--color-surface-sunken);
    color: var(--color-text-muted);
  }

  .oinput.placeholder {
    font-family: var(--font-data);
    font-size: var(--text-mono-status);
    color: var(--color-placeholder);
  }

  .consent {
    display: flex;
    flex-direction: column;
    gap: var(--space-2);
    padding: var(--space-3);
    border: var(--border-width) solid var(--color-border-strong);
    border-radius: var(--radius-lg);
    background: var(--color-surface-sunken);
    font-size: var(--text-meta);
    line-height: var(--leading-normal);
    color: var(--color-text-secondary);
  }

  .consent strong {
    font-size: var(--text-body);
    color: var(--color-text-primary);
  }

  .consent p {
    margin: 0;
  }

  .agree input {
    accent-color: var(--color-accent);
  }

  .agree input:focus-visible,
  .oinput:focus-visible {
    outline: var(--focus-ring-width) solid var(--color-focus-ring);
    outline-offset: var(--focus-halo-width);
  }

  .agree {
    display: flex;
    gap: var(--space-2);
    align-items: flex-start;
    color: var(--color-text-primary);
  }
</style>
