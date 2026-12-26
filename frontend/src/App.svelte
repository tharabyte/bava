<script lang="ts">
  /**
   * Mount point. Layout lives in Shell; this file owns the imperative
   * libraries and the wiring between them.
   */
  import { onMount, tick, untrack } from 'svelte';
  import { SvelteMap } from 'svelte/reactivity';
  import { CanvasStage } from './canvas/stage';
  import { createViewport } from './canvas/viewport';
  import { createTools } from './canvas/tools.svelte';
  import CanvasControls from './components/CanvasControls.svelte';
  import ToolRail from './components/ToolRail.svelte';
  import InsertPanel from './components/InsertPanel.svelte';
  import { createInsert, ICON_CATEGORY } from './shell/insert.svelte';
  import { createIconPicker } from './shell/icon-picker.svelte';
  import  { parseIconName, loadSet, loadedSet, type IconEntry } from './canvas/icons/sets';
  import { createIconLibrary } from './canvas/icons/library';
  import { setsWanted } from './canvas/icons/wanted';
  import { placedIcon } from './canvas/add-icon';
  import ContextMenu from './components/ContextMenu.svelte';
  import { contextMenuFor, contextSelection, EMBED_IN_DOCUMENT, overflowMenu, parseOverflowId, rightClickHit, type MenuNode } from './canvas/context-menu';
  import { PASTE_OFFSET, boundsOf, drawnBoundsOf, nudged, topLevel } from './canvas/edit';
  import { createScene, isKnown, isLocked } from './canvas/scene';
  import { carriedWith } from './canvas/containment';
  import { angleOfElement, rotatedBounds } from './canvas/rotate';
  import { findOnCanvas } from './canvas/find';
  import FindBar from './components/FindBar.svelte';
  import { createExporter, exportIO } from './canvas/export/exporter.svelte';
  import { CodeEditor, commitCode } from './canvas/code/editor';
  import { createCodeRuns } from './canvas/code/runs';
  import { createPictureLoader, loadPicture, pictureAddress, pngData } from './canvas/pictures';
  import { placedPicture } from './canvas/add-picture';
  import { picturesData } from './canvas/export/pictures-data';
  import { canvasPictureFiles, renamedPictures } from './canvas/page-pictures';
  import { mediaKind } from './docs/markdown';
  import type { Run } from './canvas/code/highlight';
  import type { Paper as BoundPaper } from '../bindings/github.com/tharabyte/bava/internal/pdfprint/models';
  import { measureCode } from './canvas/code/measure';
  import { invalidateAdvanceOnFontLoad } from './canvas/code/advance';
  import ExportDialog from './components/ExportDialog.svelte';
  import PageExportDialog from './components/PageExportDialog.svelte';
  import SpaceExportDialog from './components/SpaceExportDialog.svelte';
  import ImportDialog from './components/ImportDialog.svelte';
  import { addressImport } from './files/import-links';
  import type { Imported, ImportPlan, RunningImport, RunningZip } from './files/space.svelte';
  import { attachmentsFor, zipName } from './files/export-zip';
  import { defaultPaper, includeChoice, pdfName, spaceEntries, type Include } from './files/export-pdf';
  import { pageCss, renderPage } from './docs/print-page';
  import { pageWidth, type PageWidth } from './docs/page-settings';
  import { pagePicture, type PagePicture } from './canvas/export/page-picture';
  import { withTheme } from './canvas/export/theme';
  import type { PdfExport } from './components/PageExportDialog.svelte';
  import type { SpacePdfExport } from './components/SpaceExportDialog.svelte';
  import type { ZipFile, ZipScope } from './files/space.svelte';
  import { base64 } from './canvas/export/fonts';
  import { frameArea, framePicture } from './canvas/export/frame-picture';
  import { embedFrame, frameGroups, redrawPictures, type EmbedIO } from './files/embed-actions';
  import { filteredRows, foldersOf, lockedWith, pagesWith, tagEdits, tagsIn } from './files/tags';
  import { movedText, templateMenu, TEMPLATE_ITEM, type TemplateRef } from './files/templates';
  import type { PageText } from './files/embeds';
  import TagFilter from './components/TagFilter.svelte';
  import TagChip from './components/TagChip.svelte';
  import SaveTemplateDialog from './components/SaveTemplateDialog.svelte';
  import TemplatesDialog from './components/TemplatesDialog.svelte';
  import TemplateBar from './components/TemplateBar.svelte';
  import TagsDialog from './components/TagsDialog.svelte';
  import FramePicker from './components/FramePicker.svelte';
  import { SourcePane } from './editor/source-pane';
  import DocumentPane from './docs/DocumentPane.svelte';
  import { createRenderClient } from './ipc/render.svelte';
  import D2DiagramDialog from './components/D2DiagramDialog.svelte';
  import { createD2DiagramDialog } from './shell/d2-diagram-dialog.svelte';
  import { iconsNotFound, toElements } from './canvas/import/convert';
  import { resolveD2Icon } from './canvas/icons/d2-names';
  import { inNewFrame } from './canvas/import/in-frame';
  import { createTheme } from './styles/theme.svelte';
  import Shell from './shell/Shell.svelte';
  import { statusContext, type StatusSide } from './shell/status-context';
  import { statusLocation } from './shell/status-location';
  import { createDocument, sceneToSave } from './files/document.svelte';
  import { createSpace, type PageContent, type TrashEntry } from './files/space.svelte';
  import { folderOf, followMove, formatBytes, linksMissedMessage, launchTarget, pageTitle, saveSpaceSettings, spaceChoices, spaceMessage, treeMenu, unsavedBody, within } from './files/space-helpers';
  import { createHistory } from './canvas/history';
  import { createSelection } from './canvas/selection';
  import { createPointerHandler } from './canvas/pointer';
  import { cursorFor } from './canvas/cursor';
  import { createCurrentStyle } from './canvas/current-style';
  import { smoothPoints } from './canvas/curves';
  import { pathOf, labelField } from './canvas/arrows';
  import { keepsBrowserMenu } from './shell/native-menu';
  import { endTextPlacement, freeEndAt, insertTextAtEnd } from './canvas/arrow-text';
  import { frameThrottle } from './canvas/frame-throttle';
  import { bindingReach } from './canvas/binding';
  import { paintFor } from './canvas/paint';
  import { handleKey } from './canvas/keymap';
  import { createCanvasCommands } from './canvas/commands';
  import { wheelAction } from './canvas/navigation';
  import { LabelEditor, commitIconLabel, commitLabel, commitTable, commitText, editableAt, insertText, labelBox, tableText } from './canvas/label-editor';
  import { iconLabelSize } from './canvas/icons/icon-look';
  import { createFitter } from './canvas/fit';
  import { TABLE_PAD } from './canvas/table-layout';
  import { canvasLineWidth, measureFor } from './canvas/text-measure';
  import { carriedPictures, readCanvasClipboard } from './canvas/clipboard-read';
  import { PASTED_TEXT_WIDTH, isWrapped, longestLine, pastedText, textSize } from './canvas/paste-text';
  import { growToLabel } from './canvas/label-box';
  import { wrapLines } from './canvas/text-layout';
  import { applyStyle, brandOf, colourIsIcons, currentStyle, CODE_FONT_SIZE, setProperty, shownProperty, styleTargets, type PropertyKey } from './canvas/style';
  import SelectionToolbar from './components/SelectionToolbar.svelte';
  import { toolbarFor, type LineAction, type ToolbarControl } from './canvas/toolbar';
  import { closeLine, openLine } from './canvas/closed';
  import { readRootVariable } from './canvas/palette';
  import type { IconElement, SceneData, SceneElement } from './canvas/scene';
  import SpaceTree from './components/SpaceTree.svelte';
  import ToolIcon from './components/ToolIcon.svelte';
  import SpaceSwitcher from './components/SpaceSwitcher.svelte';
  import StartScreen from './components/StartScreen.svelte';
  import TrashDialog from './components/TrashDialog.svelte';
  import MediaSection from './components/MediaSection.svelte';
  import MediaDialog from './components/MediaDialog.svelte';
  import Splitter from './components/Splitter.svelte';
  import { mediaUsage, type AttachmentFile, type MediaItem } from './files/media';
  import SpaceSettingsDialog from './components/SpaceSettingsDialog.svelte';
  import NewSpaceDialog from './components/NewSpaceDialog.svelte';
  import ConfirmDialog from './components/ConfirmDialog.svelte';
  import { createFileActions, type Choice, type PromptKind } from './files/actions.svelte';
  import EmptyState from './components/EmptyState.svelte';
  import Splash from './components/Splash.svelte';
  import { createLaunch, LAUNCH_CAP_MS } from './shell/launch.svelte';
  import ShortcutsDialog from './components/ShortcutsDialog.svelte';
  import AboutDialog from './components/AboutDialog.svelte';
  import LicencesDialog from './components/LicencesDialog.svelte';
  import ErrorDialog from './components/ErrorDialog.svelte';
  import { installErrorHandlers, report } from './ipc/log';
  import { newRun } from './ipc/runs';
  import { issueUrl } from './shell/report-issue';
  import { readLicences } from './shell/licences';
  import { bodyKeyFor, createErrorPolicy, type GoError, type GoNotice } from './shell/errors.svelte';
  import FilesSection from './settings/FilesSection.svelte';
  import AdvancedSection from './settings/AdvancedSection.svelte';
  import CanvasSection from './settings/CanvasSection.svelte';
  import { createSettings } from './settings/settings.svelte';
  import { createRecents } from './files/recents.svelte';
  import { createAutosave } from './files/autosave.svelte';
  import { createViewState, MEDIA_SHARE } from './shell/view.svelte';
  import { createDispatcher, MENU_COMMAND_EVENT, type Command, type CommandHandlers } from './shell/commands';
  import { canvasKeyStandsDown, editTarget, fieldSelection } from './shell/edit-target';
  import {
    canvasScoped,
    currentPlatform,
    keysFor,
    matchShortcut,
    reservedByMenu,
    shortcutGroups,
    type MenuSpec,
  } from './shell/shortcuts';
  import menuSpec from '../../internal/app/menu/spec.json';
  import { Browser, Events } from '@wailsio/runtime';
  import { AnswerError, listenForAsks } from './ai/answers';
  import AgentPane from './ai/AgentPane.svelte';
  import AIPane from './ai/AIPane.svelte';
  import { createChatPane } from './ai/chat-pane.svelte';
  import type { Attachment, ChatEvent, ChatRecord } from './ai/chat.svelte';
  import type { ChatInfo } from './ai/chat-list';
  import { createLocalModel, type ModelReport } from './settings/local-model.svelte';
  import { organise, type Relocated } from './ai/organise';
  import { createAiMoves } from './files/ai-moves.svelte';
  import { createOnlineModels, type OnlineModel, type Service } from './settings/online-models.svelte';
  import { modelLabel, modelMenu } from './ai/model-list';
  import { answeredBy } from './ai/answered-by';
  import AISection from './settings/AISection.svelte';
  import { createAgentView, type AgentStatus, type Step } from './ai/agent-status.svelte';
  import { createClaims, TYPING_PAUSE, waitForPause, type Claim } from './ai/claims.svelte';
  import { createBefore } from './ai/before';
  import { createSummary } from './ai/summary.svelte';
  import ClaimBar from './ai/ClaimBar.svelte';
  import { applyToOpen } from './ai/apply';
  import { expandDiagrams } from './ai/diagrams';
  import { screenIcons } from './ai/icon-check';
  import { screenDocument } from './ai/doc-checks';
  import { checkers } from './ai/checkers';
  import type { PageEdit } from './ai/page-edits';
  import { SIZING_VARIABLES } from './canvas/fit';
  import { pageAnswers } from './ai/page-answers';
  import { pageWork } from './ai/page-worker-client';
  import { systemClipboard } from './ipc/clipboard';
  import { followAction, followBeside, joinFile, outsideTarget, resolveLink, type Move } from './docs/links';
  import { relinkEdits } from './docs/page-links';
  import { addMedia, type MediaFile } from './docs/add-media';
  import { AgentService, ChatService, ExportService, FileService, IconService, LogService, MenuService, ModelService, QuitService, SpaceService } from '../bindings/github.com/tharabyte/bava/internal/app';
  import { t } from './i18n/t';
  import { createSearch } from './files/search.svelte';
  import type { SearchHit } from './files/space.svelte';
  import { ATTACHMENTS } from './files/attachments';
  import SearchPalette from './components/SearchPalette.svelte';
  import CommandPalette from './components/CommandPalette.svelte';
  import { createRecent, paletteCommands, paletteGroups } from './shell/palette';
  import type { MessageKey } from './i18n/messages';

  const theme = createTheme();

  // Constructed at initialisation so the effects below can close over them.
  // They are inert until mounted, and both guard against being used before.
  const canvas = new CanvasStage();
  const viewport = createViewport();
  const doc = createDocument();
  const space = createSpace();
  const tools = createTools();
  const history = createHistory({ elements: [] });
  const selection = createSelection();
  // Set when the canvas is mounted: puts the right cursor on it now.
  let cursorUpdate: (() => void) | null = null;
  // A new tool is a new cursor, before the pointer moves.
  $effect(() => {
    void tools.active;
    cursorUpdate?.();
  });
  // The style a new element takes: the last chosen, for this session.
  const newElementStyle = createCurrentStyle();
  // Sizing as drawn, shared with the page worker.
  const fitter = createFitter(readRootVariable);
  /** The height a labelled shape needs for its label as drawn: it never stays shorter. */
  const shapeLabelHeight = (element: SceneElement) => fitter.shapeLabelHeight(element);

  /** A shape from D2 diagram grown to its label about its centre, where the layout placed it. */
  function fitArriving(element: SceneElement) {
    const before = element.h;
    if (growToLabel(element, shapeLabelHeight)) element.y -= (element.h - before) / 2;
    // An icon's label measured as it is drawn.
    refit(element);
  }

  /** After a style change: a code block refitted, a shape grown to its label. */
  function refit(element: SceneElement) {
    fitter.refit(element);
  }

  const pointer = createPointerHandler({
    history,
    selection,
    tools,
    labelHeight: shapeLabelHeight,
    iconLabelSize: (element) => {
      const paint = paintFor(element, readRootVariable);
      return iconLabelSize(element as IconElement, element.label, canvasLineWidth(`${paint.font.size}px ${paint.font.family}`), paint.font);
    },
    newStyle: (type) => newElementStyle.for(type),
    bindingEnabled: () => settingsState.arrowBinding,
    midpointSnap: () => settingsState.midpointSnap,
    // Snapping to objects: its reach is 8 screen px at any zoom,
    // and only what is on screen is snapped to.
    objectSnap: () => settingsState.objectSnap,
    snapDistance: () => (parseFloat(readRootVariable('--size-snap-distance')) || 0) / viewport.zoom,
    visibleBox: () => {
      const { width, height } = canvas.size();
      if (!width || !height) return null;
      const corner = viewport.screenToScene({ x: 0, y: 0 });
      return { x: corner.x, y: corner.y, w: width / viewport.zoom, h: height / viewport.zoom };
    },
    // Half a handle's on-screen side, in scene units at the current zoom.
    handleSize: () => (parseFloat(readRootVariable('--size-selection-handle')) || 0) / 2 / viewport.zoom,
    // Half the trail's on-screen width, in scene units: what the trail visibly covers.
    eraserTolerance: () => (parseFloat(readRootVariable('--size-eraser-trail')) || 0) / 2 / viewport.zoom,
    // How near a click counts as hitting a line, in scene units at this zoom.
    hitTolerance,
    // How near an arrow end must come to a shape to attach, at this zoom.
    bindingReach: () => bindingReach(viewport.zoom),
    // The shortest segment that offers a bend, in scene units at this zoom.
    bendMinSegment: () => (parseFloat(readRootVariable('--size-bend-min-segment')) || 0) / viewport.zoom,
    // How near a press must come to a line's point, in scene units at this zoom.
    pointHit: () => (parseFloat(readRootVariable('--size-point-hit')) || 0) / viewport.zoom,
    segmentMin: () => (parseFloat(readRootVariable('--size-point-handle')) || 0) / 2 / viewport.zoom,
    pointHandle: () => (parseFloat(readRootVariable('--size-point-handle')) || 0) / viewport.zoom,
    bentBoxPadding: () => (parseFloat(readRootVariable('--size-bent-box-padding')) || 0) / viewport.zoom,
    labelDrag: () => (parseFloat(readRootVariable('--size-label-drag')) || 0) / viewport.zoom,
    bendInsertDistance: () => (parseFloat(readRootVariable('--size-bend-insert')) || 0) / viewport.zoom,
    minLinear: () => (parseFloat(readRootVariable('--size-min-linear')) || 0) / viewport.zoom,
    confirmDistance: () => (parseFloat(readRootVariable('--size-line-confirm')) || 0) / viewport.zoom,
    // A code block whose editor is open has no handles to press.
    editingText: () => canvas.editing(),
    // An arrow's label as the stage draws it, for sliding it along the arrow.
    labelBounds: (id) => canvas.labelBounds(id),
    // How far a press must travel to be a drag, in scene units at this zoom.
    dragThreshold: () => (parseFloat(readRootVariable('--size-drag-threshold')) || 0) / viewport.zoom,
    // The rotate handle's distance above the selection, as the stage draws it.
    rotateGap: () => (parseFloat(readRootVariable('--size-rotate-gap')) || 0) / viewport.zoom,
    // A placed code block is sized the way a committed one is.
    codeMetrics,
  });
  // A code block pasted a new size re-wraps and grows to its code.
  const canvasCommands = createCanvasCommands({ history, selection, afterPasteStyle: refit });

  /** How near a click counts as hitting a line, in scene units at the current zoom. */
  function hitTolerance() {
    return (parseFloat(readRootVariable('--size-hit-tolerance')) || 0) / viewport.zoom;
  }

  /** The editor that opens over a code block, and the block it is on. */
  let codeEditor: CodeEditor | null = null;

  /**
   * The metrics a code block is measured and drawn with, from the tokens, at
   * the block's own size when given one.
   */
  function codeMetrics(element?: SceneElement) {
    return fitter.codeMetrics(element);
  }

  /**
   * The tokenised code every drawing path reads: the stage as it arrives, and
   * an export from the same map, so a file cannot be coloured differently
   * from the canvas it came from.
   */
  const codeRuns = createCodeRuns({ onRuns: (id, runs) => canvas.setCodeRuns(id, runs) });

  const highlightBlocks = (scene: SceneData) => codeRuns.update(scene);

  /** The pictures picture elements show, loaded once per file of the open Space. */
  const pictures = createPictureLoader({
    arrived: (file, picture) => canvas.setPicture(file, picture),
    loading: (count) => (picturesLoading = count),
  });
  /** Pictures still loading, shown on the canvas as `data-pictures`, for what waits on them. */
  let picturesLoading = $state(0);
  let picturesRoot: string | null = null;

  /** Load what the scene's picture elements show; a page outside a Space shows them missing. */
  function loadPictures(scene: SceneData) {
    const root = space.root;
    if (root !== picturesRoot) {
      picturesRoot = root;
      // Another Space's files, or loads still under way for it, share no names with this one's.
      pictures.reset();
      canvas.clearPictures();
    }
    const files = scene.elements.flatMap((e) => (e.type === 'image' ? [e.file] : []));
    if (root) pictures.want(root, files);
    else for (const file of files) canvas.setPicture(file, null);
  }


  /** Load the bundled sets the scene's icons name; each draws once its set arrives. */
  function loadIcons(scene: SceneData) {
    for (const set of setsWanted(scene.elements)) {
      if (loadedSet(set)) continue;
      iconsLoading += 1;
      loadSet(set)
        .then(
          () => canvas.iconsArrived(),
          () => {},
        )
        .finally(() => (iconsLoading -= 1));
    }
  }

  /** Open the editor over a code block, sized and placed as it is drawn. */
  function editCode(element: SceneElement) {
    if (!codeEditor) return;
    const block = element as SceneElement & { code: string; language?: string };
    const topLeft = viewport.sceneToScreen({ x: element.x, y: element.y });
    void codeEditor.open({
      code: block.code,
      language: block.language,
      rect: {
        x: topLeft.x,
        y: topLeft.y,
        width: Math.max(element.w, 1) * viewport.zoom,
        height: Math.max(element.h, 1) * viewport.zoom,
      },
      angle: angleOfElement(element),
      zoom: viewport.zoom,
      // Typed at the block's own size.
      // Its stylesheet's size is the code token: scaled from that to the block's.
      fontScale: ((element as { fontSize?: number }).fontSize ?? CODE_FONT_SIZE) / (parseFloat(readRootVariable('--text-code')) || CODE_FONT_SIZE),
      isReserved: reservedByMenu(menuSpec as MenuSpec, platform),
      // Grows as it is typed in, measured as the block will be on commit.
      measure: (code) => {
        // At the block's width: it wraps, and only grows taller.
        const size = measureCode(code, codeMetrics(element), element.w);
        // A block made taller than its code keeps that height while typed in.
        return { width: size.width * viewport.zoom, height: Math.max(size.height, element.h) * viewport.zoom };
      },
      onCommit: (code) => {
        canvas.setEditing(null);
        commitCode(history, element.id, code, codeMetrics(element));
        commit();
        void highlightBlocks(history.current);
      },
    });
    // After `open`, which first closes an editor already open (and so clears
    // what is marked edited): the block loses its outline and handles.
    canvas.setEditing(element.id);
  }

  // D2 diagram: its own render client, so previewing a diagram being
  // written never disturbs the document's own render, and the debounce and
  // staleness rules come with it.
  const d2DiagramClient = createRenderClient({ debounceMs: () => settingsState.debounceMs });
  let d2DiagramOpen = $state.raw(false);
  // A closed editor wants no diagram: the render under way stops.
  $effect(() => {
    if (!d2DiagramOpen) d2DiagramClient.cancel();
  });
  // What the dialog's preview is laid out with, and so what Insert uses.
  const d2DiagramDialog = createD2DiagramDialog({
    request: (source, layout) => d2DiagramClient.request(source, layout),
    defaultEngine: () => settingsState.layoutEngine,
    saveDefault: async (engine) => reportSettingsError(await settingsState.setLayoutEngine(engine)),
  });

  // Opened from the page (`/` D2 diagram): Insert puts the diagram in
  // a frame of its own and embeds that frame at the caret.
  let d2DiagramForPage = false;

  /**
   * The icons a D2 diagram may name: loaded as its dialog opens, the library
   * read again each time, so its icons resolve as it is typed. Each read
   * counts, so the note of what is missing follows the library.
   */
  let d2IconReads = $state(0);
  let d2Icons: Promise<unknown> | null = null;
  async function loadD2Icons(): Promise<void> {
    d2Icons ??= Promise.allSettled([loadSet('line'), loadSet('logo')]);
    await Promise.all([d2Icons, readIconLibrary()]);
    // A set that could not load is tried again the next time.
    if (!loadedSet('line') || !loadedSet('logo')) d2Icons = null;
    d2IconReads += 1;
  }
  const d2IconsMissing = $derived(d2IconReads > 0 ? iconsNotFound(d2DiagramClient.state.layout, resolveD2Icon) : []);
  /** An insert waiting for the icons: a second press inserts nothing more. */
  let d2Inserting = false;

  function openD2DiagramDialog() {
    if (!canvasShown()) return;
    void loadD2Icons();
    d2DiagramForPage = false;
    d2DiagramOpen = true;
    d2DiagramDialog.open(DIAGRAM_STARTER);
  }

  /** `/` D2 diagram, once the page is in a Space. */
  async function openD2DiagramForPage() {
    if (!embedIO.inSpace() && !(await embedIO.offerSpace())) return;
    void loadD2Icons();
    d2DiagramForPage = true;
    d2DiagramOpen = true;
    d2DiagramDialog.open(DIAGRAM_STARTER);
  }

  /** What the dialog opens with: enough to show that something happens. */
  const DIAGRAM_STARTER = 'a -> b';

  async function insertD2Diagram() {
    if (d2Inserting) return;
    // What is inserted is what was showing when Insert was pressed.
    const layout = d2DiagramClient.state.layout;
    // Icons resolve against sets that are loaded: almost always already, as the dialog opened.
    if (d2IconReads === 0) {
      d2Inserting = true;
      try {
        await loadD2Icons();
      } finally {
        d2Inserting = false;
      }
      // Closed while waiting: nothing is inserted.
      if (!d2DiagramOpen) return;
    }
    if (layout.shapes.length === 0 && layout.connections.length === 0) return;
    if (d2DiagramForPage) {
      insertD2DiagramInPage(layout);
      return;
    }
    // Centred on what the user is looking at, at the diagram's own size.
    const centre = viewport.screenToScene({
      x: (canvasHostEl?.clientWidth ?? 0) / 2,
      y: (canvasHostEl?.clientHeight ?? 0) / 2,
    });
    canvasCommands.insertDiagram(toElements(layout, { at: centre, fit: fitArriving, resolveIcon: resolveD2Icon, measureText: fitter.measureText }));
    // The engine used becomes the default, so the next dialog opens with it.
    void d2DiagramDialog.inserted();
    d2DiagramOpen = false;
    commit();
    syncSelection();
  }
  /** The diagram in a new frame below the canvas's content, embedded at the page's caret. */
  function insertD2DiagramInPage(layout: typeof d2DiagramClient.state.layout) {
    canvasCommands.insertDiagram(
      inNewFrame(history.current, toElements(layout, { at: { x: 0, y: 0 }, fit: fitArriving, resolveIcon: resolveD2Icon, measureText: fitter.measureText }), t('frames.diagram')),
    );
    void d2DiagramDialog.inserted();
    d2DiagramOpen = false;
    d2DiagramForPage = false;
    commit();
    // The new frame: the one inserted that no other frame holds.
    const frame = history.current.elements.find((element) => element.type === 'frame' && element.frame === undefined && selection.has(element.id));
    if (frame) void embedPicked(frame.id, null);
  }

  // Export: the dialog's settings and what each button does. The drawing
  // itself is pure code under `canvas/export/`.
  const exporter = createExporter({
    scene: () => history.current,
    selection: () => selection.ids,
    documentName: () => doc.path?.replace(/^.*[\\/]/, '') || t('file.untitled'),
    notify,
    codeRuns: () => codeRuns.all(),
    // The columns an export draws on are the ones the canvas measured.
    monoAdvance: () => codeMetrics().advance,
    pictures: (elements) => picturesData(space.root, elements),
    // The pictures the canvas has loaded, as data: the preview fetches nothing.
    picturesShown: () => {
      const root = space.root;
      const files = history.current.elements.flatMap((e) => (e.type === 'image' ? [e.file] : []));
      return Object.fromEntries(
        files.map((file) => {
          const picture = root ? pictures.get(root, file) : null;
          return [file, picture ? pngData(picture) : null];
        }),
      );
    },
    io: exportIO({
      choosePath: async (suggested) => (await FileService.ChooseFileToSave(suggested)).path || null,
      save: (path, contents) => ExportService.Save(path, contents),
    }),
  });
  // Drawn when the dialog is open or a setting changes, never from inside the
  // markup: the preview swaps `data-theme` for the length of the draw, which
  // has no business happening during a render pass.
  const exportPreview = $derived(exporter.isOpen ? exporter.preview() : '');

  const view = createViewState();
  const settingsState = createSettings();
  const recents = createRecents();
  const platform = currentPlatform();
  const shortcuts = shortcutGroups(menuSpec as MenuSpec, platform);
  const shortcutFor = matchShortcut(menuSpec as MenuSpec, platform);
  const canvasOnly = canvasScoped(menuSpec as MenuSpec);
  let zoom = $state.raw(viewport.zoom);
  let hasSelection = $state.raw(false);
  // Whether Copy Styles has copied anything, for the native menu.
  let canPasteStyles = $state.raw(false);
  let settingsOpen = $state(false);
  // The section Settings opens at: AI when the AI pane asks, else the first.
  let settingsSection = $state<string | undefined>(undefined);

  // What the user's own agent is doing in bava, for the AI pane and settings.
  const agentView = createAgentView();
  // The pages the AI holds, read-only for the user, and when they last typed.
  const claims = createClaims();
  // The record of the agent's round, shown when its last claim ends.
  const roundSummary = createSummary();
  /** The user's Stop on a page the AI holds: what it changed stays, nothing more comes. */
  function stopClaim(page: string) {
    void AgentService.StopClaim(page);
  }
  // The AI's renames and moves, for ⌘Z in the Files tree.
  const aiMoves = createAiMoves();
  // A model on this computer, as AI settings connect it; nothing is called before Connect.
  const localModel = createLocalModel(
    {
      connect: async (kind, address) => {
        const answer = await ModelService.Connect(kind, address);
        return { models: answer.models ?? [], problem: answer.problem };
      },
      read: async (kind, address, model) => (await ModelService.Read(kind, address, model)) as ModelReport,
    },
    { get local() { return settingsState.local; }, setLocal: (changes) => settingsState.setLocal(changes).then(reportSettingsError).then(() => '') },
  );
  // Online models with the user's keys: the keys go to Go and its password safe, never to settings.
  const onlineModels = createOnlineModels(
    {
      services: async () => ((await ModelService.Services()) ?? []) as Service[],
      checkKey: async (service, address, key, agreed) => {
        const r = await ModelService.CheckKey(service, address, key, agreed);
        return { models: r.models ?? [], rooms: (r.rooms ?? {}) as Record<string, number>, problem: r.problem, cause: r.cause };
      },
      add: (model, key) => ModelService.AddOnline(model, key),
      remove: (id) => ModelService.RemoveOnline(id),
      withdraw: () => ModelService.Withdraw(),
      checkSavedKey: async (id) => {
        const r = await ModelService.CheckSavedKey(id);
        return { models: r.models ?? [], rooms: (r.rooms ?? {}) as Record<string, number>, problem: r.problem, cause: r.cause };
      },
    },
    {
      get online() {
        return settingsState.online;
      },
      get consent() {
        return settingsState.aiConsent;
      },
      get active() {
        return settingsState.activeModel;
      },
      get localSetUp() {
        return localModel.setUp;
      },
      save: (changes) => settingsState.saveAI(changes as never).then(reportSettingsError).then(() => ''),
    },
  );
  /** "model · service" for a chat error: see `ai/answered-by.ts`. */
  const errorAnsweredBy = (model?: string) =>
    answeredBy({ model, online: settingsState.online as OnlineModel[], services: onlineModels.services, active: settingsState.activeModel, local: localModel.setUp ? settingsState.local.localModel : '' });
  /** Delete a chat: asked first, as it cannot be undone. */
  async function deleteChat(id: string) {
    // Named as the list names it, or, for the open chat, from its first message.
    const first = chatPane.chat.id === id ? chatPane.chat.items.find((i) => i.kind === 'user') : undefined;
    const name = chatPane.list.find((c) => c.id === id)?.name ?? (first?.kind === 'user' ? first.text.split('\n')[0] : '');
    if (!(await confirm(t('chat.delete.title'), t('chat.delete.body').replace('{name}', name), t('chat.delete.confirm'), true))) return;
    const problem = await chatPane.deleteChat(id);
    if (problem) notify(problem);
  }
  /** Withdraw consent: asked first, as it deletes every key. */
  async function withdrawConsent() {
    if (await confirm(t('settings.ai.online.withdraw.title'), t('settings.ai.online.withdraw.body'), t('settings.ai.online.withdraw.yes'), true)) await onlineModels.withdraw();
  }
  // The models that can answer, and the one that does.
  const models = $derived({
    local: localModel.setUp ? settingsState.local.localModel : '',
    localApp:
      settingsState.local.localApp === 'ollama'
        ? t('settings.ai.local.app.ollama')
        : settingsState.local.localApp === 'lmstudio'
          ? t('settings.ai.local.app.lmstudio')
          : '',
    online: settingsState.online as OnlineModel[],
    active: settingsState.activeModel,
  });
  // The chat with that model: the open chat, the message box, the Space's chats.
  const chatPane = createChatPane(
    {
      chats: async (root) => ((await ChatService.Chats(root)) ?? []) as unknown as ChatInfo[],
      open: async (root, id) => {
        const opened = await ChatService.Open(root, id);
        return { records: (opened.records ?? []) as unknown as ChatRecord[], needsPicking: opened.needsPicking ?? [] };
      },
      newId: () => ChatService.New(),
      send: (root, id, draft) => ChatService.Send(root, id, draft),
      retry: (root, id, draft) => ChatService.Retry(root, id, draft),
      continue: (root, id) => ChatService.Continue(root, id),
      stop: async (id) => void (await ChatService.Stop(id)),
      delete: (root, id) => ChatService.Delete(root, id),
      pick: async (kind) => {
        try {
          const picked = await ChatService.Pick(kind);
          return picked.path ? (picked as Attachment) : null;
        } catch (error) {
          void report(error, 'attach');
          return null;
        }
      },
    },
    { space: () => space.root, openPage: () => openRel },
  );
  // What the AI pane shows: the chat once a model is set up, else the agent's
  // view while agents are allowed, else the three ways in.
  const aiMode = $derived(
    localModel.setUp || settingsState.online.length > 0
      ? chatPane.view === 'agent'
        ? 'agent'
        : chatPane.view
      : settingsState.allowAgents || agentView.current.on
        ? 'agent'
        : 'setup',
  );
  let aiPaneShown: AIPane | undefined = $state();
  // The Space's pages, for Attach ▸ A page from this Space.
  let attachablePages = $state.raw<{ name: string; path: string }[]>([]);
  $effect(() => {
    void space.root;
    untrack(() => {
      void chatPane.spaceChanged();
      aiMoves.clear();
      void space.index(false).then((pages) => (attachablePages = (pages ?? []).map(({ name, path }) => ({ name, path }))));
    });
  });
  // The selection on the page or canvas goes with a message as a chip.
  $effect(() => {
    const shapes = selectedIds.length;
    untrack(() => chatPane.composer.select({ shapes, text: shapes > 0 ? '' : (docPane?.selectedText() ?? '') }));
  });
  $effect(() => {
    const follow = () => {
      if (selectedIds.length === 0) chatPane.composer.select({ shapes: 0, text: docPane?.selectedText() ?? '' });
    };
    document.addEventListener('selectionchange', follow);
    return () => document.removeEventListener('selectionchange', follow);
  });

  // A chat reply's changes to the open page, by page: its later changes join
  // the first, so one ⌘Z takes the reply's changes back. A page given back
  // ends it.
  const replyEdits = new SvelteMap<string, string>();

  /** A change applied for the AI: counted in the summary of whoever made it. */
  function recordChange(holder: string, path: string, report: { applied: string[]; refused: string[] }) {
    if (holder === 'agent') roundSummary.record(path, report);
    else if (holder.startsWith('chat:')) chatPane.forChat(holder.slice('chat:'.length))?.changed(path, report);
  }

  /** View ▸ Ask AI About Selection: the pane open, the selection attached, the cursor in the box. */
  function askAIAboutSelection() {
    if (!view.showsAI) view.toggleAI();
    if (localModel.setUp) chatPane.view = 'chat';
    chatPane.composer.select({ shapes: 0, text: '' });
    chatPane.composer.select({ shapes: selectedIds.length, text: selectedIds.length > 0 ? '' : (docPane?.selectedText() ?? '') });
    void tick().then(() => aiPaneShown?.focus());
  }

  /** Attach's entries: this page and the selection when there are, a page of the Space, a folder, a file, a picture. */
  const attachItems = $derived.by((): MenuNode[] => {
    const items: MenuNode[] = [];
    if (openRel) items.push({ kind: 'item', id: 'page', label: t('chat.attach.page'), keys: '' });
    if (chatPane.composer.selection === null && (selectedIds.length > 0)) items.push({ kind: 'item', id: 'selection', label: t('chat.attach.selection'), keys: '' });
    if (attachablePages.length > 0) {
      items.push({
        kind: 'submenu',
        id: 'pages',
        label: t('chat.attach.otherPage'),
        items: attachablePages.slice(0, 200).map((page) => ({ kind: 'item' as const, id: `page:${page.path}`, label: page.name, keys: '' })),
      });
    }
    items.push({ kind: 'separator' });
    items.push({ kind: 'item', id: 'folder', label: t('chat.attach.folder'), keys: '' });
    items.push({ kind: 'item', id: 'file', label: t('chat.attach.file'), keys: '' });
    items.push({ kind: 'item', id: 'picture', label: t('chat.attach.picture'), keys: '' });
    return items;
  });

  function attachChosen(id: string) {
    if (id === 'page' && openRel) chatPane.attachPage(openRel);
    else if (id === 'selection') chatPane.composer.select({ shapes: selectedIds.length, text: '' });
    else if (id.startsWith('page:')) chatPane.attachPage(id.slice('page:'.length));
    else if (id === 'folder' || id === 'file' || id === 'picture') void chatPane.attach(id);
  }
  // Pages the AI changed off screen, as they were before, for ⌘Z on opening.
  const before = createBefore();
  // How often each page's broken D2 or equations have gone back to the AI.
  const docTries = new Map<string, number>();
  /** The AI's change checked before it goes in: icon names, then D2 and equations. */
  async function screenAgentChange(path: string, change: PageEdit) {
    const icons = await screenAgentIcons(change);
    const checked = await screenDocument(icons.edit, path, checkers, docTries);
    return { edit: checked.edit, refused: [...icons.refused, ...checked.refused], notes: checked.notes };
  }

  /** The AI's icon names checked against every set, the bundled ones loaded first. */
  async function screenAgentIcons(change: PageEdit) {
    await Promise.all((['line', 'solid', 'logo'] as const).map((set) => loadSet(set)));
    return screenIcons(change, (name) => {
      const ref = parseIconName(name);
      return ref !== null && (loadedSet(ref.set) ?? []).some((icon) => icon.name === ref.name);
    });
  }

  /** The bundled fonts, for the page worker to measure with as the window does. */
  const pageFonts = () => ({
    Geist: new URL('/fonts/Geist-Variable.woff2', location.href).href,
    'Geist Mono': new URL('/fonts/GeistMono-Variable.woff2', location.href).href,
  });
  let lastEditAt = 0;
  /** The plug follows AI settings: allowed or not, its port, whether the AI may edit, its idle time. */
  async function configureAgent() {
    try {
      await agentView.configure(
        async () => (await AgentService.Configure(settingsState.allowAgents, settingsState.agentPort, settingsState.allowAIEdits, settingsState.agentIdleMinutes)) as AgentStatus,
      );
    } catch (error) {
      void report(error, 'agent-configure');
    }
  }
  // The right-click menu, and where it opens.
  let contextMenu = $state.raw<{ items: MenuNode[]; anchor: { x: number; y: number } } | null>(null);

  function selectionInfo() {
    const selected = history.current.elements.filter((e) => selection.has(e.id));
    const units = topLevel(createScene(history.current), selected).length;
    return {
      units,
      canGroup: units >= 2,
      canUngroup: selected.some((e) => e.type === 'group'),
      canPasteStyles: canvasCommands.canPasteStyles,
      hasLocked: canvasCommands.hasLocked,
      // One frame alone: it can be embedded in the page.
      frame: selected.length === 1 && selected[0].type === 'frame' && doc.isOpen,
    };
  }

  /**
   * Opened after the event that asked for it has finished: opened during it,
   * the same right-click reaches the menu's outside-interaction check and
   * closes it at once.
   */
  function openContextMenu(anchor: { x: number; y: number }, overflow: ToolbarControl[] = []) {
    const host = canvasHostEl?.getBoundingClientRect();
    contextSpot = host ? viewport.screenToScene({ x: anchor.x - host.left, y: anchor.y - host.top }) : null;
    // Paste is offered when the system clipboard holds something to paste,
    // copied in any window or app.
    void systemClipboard
      .text()
      .catch(() => '')
      .then((text) => {
        const items = [...contextMenuFor({ ...selectionInfo(), canPaste: text.trim() !== '' }), ...overflowMenu(overflow)];
        setTimeout(() => (contextMenu = { items, anchor }));
      });
  }

  // The insert panel beside the rail.
  let insertOpen = $state(false);
  /** Icon sets and the custom library still loading, shown on the canvas as `data-icons`, for what waits on them. */
  let iconsLoading = $state(0);
  const insert = createInsert();
  /** The + panel's Icon category: the bundled sets as they load, and the custom library. */
  const iconPicker = createIconPicker({ load: loadSet, custom: () => readIconLibrary() });

  const customIcons = createIconLibrary({
    list: () => IconService.List(),
    load: loadPicture,
    pictured: (svg, picture) => canvas.setIconPicture(svg, picture),
    arrived: () => canvas.iconsArrived(),
  });

  /** The custom library read again (when Custom opens, after a change): `data-icons` waits on it. */
  async function readIconLibrary(): Promise<IconEntry[]> {
    iconsLoading += 1;
    try {
      return await customIcons.read();
    } finally {
      iconsLoading -= 1;
    }
  }

  /** A library change's problem as the panel says it; a refused name keeps Go's reason, which names it. */
  function iconProblem(problem: { error: string; code: string }): string {
    if (!problem.error) return '';
    if (problem.code === 'notFound') return t('insert.iconGone');
    if (problem.code === 'refused') return problem.error;
    return t('insert.iconFailed');
  }

  /** What the + panel's Custom tab does to the library. */
  const iconLibrary = {
    add() {
      void IconService.Add().then((result) => {
        if (result.error) notify(result.error);
        else if ((result.problems ?? []).length > 0) notify((result.problems ?? []).join('; '));
        // Read again by the Custom tab, which hands it to the canvas too.
        iconPicker.refresh();
      });
    },
    showFolder() {
      void IconService.ShowFolder().then((problem) => problem.error && notify(iconProblem(problem)));
    },
    async rename(from: string, to: string) {
      return iconProblem(await IconService.Rename(from, to));
    },
    async remove(name: string) {
      return iconProblem(await IconService.Delete(name));
    },
  };

  function openInsertPanel() {
    insert.reset();
    iconPicker.reset();
    insertOpen = true;
  }

  /** Canvas ▸ Icon: the + panel, opened at its Icon category. */
  function openIconPicker() {
    if (!canvasShown()) return;
    insert.reset();
    iconPicker.reset();
    insert.choose(insert.entries.indexOf(ICON_CATEGORY));
    insertOpen = true;
  }

  /** An icon picked in the panel, in the middle of the view, selected. */
  function placeIcon(icon: string) {
    canvasCommands.pasteElements([placedIcon(icon, { x: 0, y: 0 })], viewMiddle());
    commit();
    syncSelection();
  }

  /** Close the panel; the rail gives focus back to its + button. */
  function closeInsertPanel() {
    insertOpen = false;
  }
  let aboutOpen = $state(false);
  // Which bava this is, for About; empty until Go has answered.
  let version = $state('');
  let licencesOpen = $state(false);
  let licencesText = $state.raw('');
  async function openLicences() {
    aboutOpen = false;
    licencesOpen = true;
    if (licencesText) return;
    try {
      licencesText = await readLicences();
    } catch (error) {
      void report(error, 'licences');
      licencesOpen = false;
      notify(t('licences.failed'));
    }
  }
  let shortcutsOpen = $state(false);
  // A passing message for the status bar: a command or a setting that failed.
  let notice = $state.raw<string | null>(null);
  let noticeTimer: ReturnType<typeof setTimeout> | undefined;

  // The canvas is on screen only with a document open and a view that shows it.
  // Hidden, it takes no keys: Backspace must not empty a canvas nobody can see.
  const canvasShown = () => doc.isOpen && view.showsCanvas;
  /** What a Media item carries when dragged: its attachment's name. */
  const ATTACHMENT_DRAG = 'application/x-bava-attachment';
  /** Whether a file is a picture, by its type: only pictures go on the canvas. */
  const isPictureName = (name: string) => mediaKind(name) === 'image';

  /** A point in the window, in the scene when it is over the canvas shown; null elsewhere. */
  function canvasAt(x: number, y: number): { x: number; y: number } | null {
    if (!canvasShown() || !canvasHostEl) return null;
    const rect = canvasHostEl.getBoundingClientRect();
    if (x < rect.left || x > rect.right || y < rect.top || y > rect.bottom) return null;
    return viewport.screenToScene({ x: x - rect.left, y: y - rect.top });
  }

  /** The scene point under the pointer while it is over the canvas: where a paste lands. */
  let pointerOnCanvas: { x: number; y: number } | null = null;
  /** Where the right-click menu was opened, in the scene: where its Paste lands. */
  let contextSpot: { x: number; y: number } | null = null;
  /** Counts scenes loaded, so a copy knows whether it is pasted in the page it came from. */
  let sceneLoads = 0;
  /** The last canvas copy in this window: what it held, as text, and in which scene. */
  let lastCopy: { elements: string; scene: number } | null = null;
  /** The clipboard write of the last Copy or Cut, which a Paste right after waits for. */
  let copying: Promise<void> = Promise.resolve();

  // The splash covers the window until settings and fonts have loaded.
  const settingsLoad = settingsState.load();
  // Agents connect only once the settings say they may.
  void settingsLoad.then(configureAgent);
  const launch = createLaunch({
    settings: settingsLoad,
    // jsdom has no FontFaceSet.
    fonts: document.fonts?.ready ?? Promise.resolve(),
    capMs: LAUNCH_CAP_MS,
  });

  // The ways out of the no-file state, with the keys the menu binds.
  const noFileHints = [
    { keys: keysFor(menuSpec as MenuSpec, 'file.open', platform), label: t('empty.noFile.open') },
    { keys: keysFor(menuSpec as MenuSpec, 'file.new', platform), label: t('empty.noFile.new') },
  ];

  const errors = createErrorPolicy({ notify: () => notify(t('error.another')), translate: t });

  const errorTitle = {
    unexpected: t('error.unexpected.title'),
    unexpectedExit: t('error.unexpectedExit.title'),
    webviewReloaded: t('error.webviewReloaded.title'),
  };

  async function copyText(text: string, confirmation: string) {
    await systemClipboard.setText(text);
    notify(confirmation);
  }

  async function openLogsFolder() {
    if (await LogService.OpenLogsFolder()) notify(t('error.logsUnavailable'));
  }

  function reportSettingsError(error: string) {
    if (error) notify(t('error.settingsSave'));
  }

  function notify(message: string) {
    notice = message;
    clearTimeout(noticeTimer);
    noticeTimer = setTimeout(() => (notice = null), 6000);
  }

  // The scene itself is not reactive (`canvas.md` forbids reactive geometry),
  // so the current snapshot is published here and the render effect reads it.
  // A counter would work too, but this makes the dependency the actual data.
  let published = $state.raw<SceneData>(history.current);

  // Selection is plain state inside the canvas; the menu's arrange items read
  // this copy of whether anything is selected.
  // The selection's ids, published for the colour bar; selection itself is
  // plain state inside the canvas.
  let selectedIds = $state.raw<string[]>([]);
  // The pointer's modes, published as the selection is: a line being drawn
  // by clicks (the toolbar is its Done button), and the line in point editing.
  let drawingByClicks = $state(false);
  let editingPointsOf = $state<string | null>(null);
  const toolbar = $derived(toolbarFor(published, selectedIds, { drawing: drawingByClicks, editing: editingPointsOf }));
  // What a style or property choice is written to: a group as its members.
  const styleIds = $derived(styleTargets(published, selectedIds));
  /** What each property control shows for the selection. */
  const toolbarProperties = $derived(
    Object.fromEntries(
      toolbar.controls
        .filter((control) => control.kind !== 'colour')
        .map((control) => [control.id, shownProperty(published, styleIds, control.id as PropertyKey)]),
    ),
  );
  /**
   * How many controls the row has room for. A control is a square button plus
   * its gap; the row keeps a margin either side of the canvas. Until the first
   * measurement the row shows everything: measuring happens before paint, and
   * a guessed number here would be a second copy of the tokens.
   */
  let toolbarCapacity = $state.raw(Number.POSITIVE_INFINITY);

  function measureToolbar(width: number) {
    // The tokens are the only source for these sizes; without a stylesheet
    // (a test, a plain browser) nothing is measured and the row stays whole.
    const button = parseFloat(readRootVariable('--size-row'));
    const gap = parseFloat(readRootVariable('--space-1'));
    const margin = parseFloat(readRootVariable('--space-6')) * 2;
    if (!Number.isFinite(button + gap + margin)) return;
    toolbarCapacity = Math.max(1, Math.floor((width - margin) / (button + gap)));
  }

  // Changing tool finishes a line being drawn click by click,
  // and keeps the tool picked; Line to Arrow and back finishes it too.
  let drawingWith = tools.active;
  $effect(() => {
    const tool = tools.active;
    // Guides belong to the tool that drew them.
    if (tool !== drawingWith) canvas.setSnapGuides([]);
    if (tool !== drawingWith && pointer.drawingPoints) {
      pointer.finishPoints({ keepTool: true });
      canvas.setBindingCandidates([]);
      commit();
      canvas.render(history.current);
    }
    drawingWith = tool;
  });

  function syncSelection() {
    hasSelection = canvasCommands.hasSelection;
    selectedIds = selection.ids;
    canvas.setSelection(selection.ids);
    // Point editing is drawn with the selection it belongs to.
    canvas.setPointEditing(pointer.editingPoints);
    drawingByClicks = pointer.drawingPoints;
    editingPointsOf = pointer.editingPoints?.id ?? null;
  }

  /** A line action from the toolbar. */
  function onLineAction(action: LineAction) {
    if (action === 'finishLine') {
      pointer.finishPoints();
      canvas.setBindingCandidates([]);
      commit();
      canvas.render(history.current);
      return;
    }
    if (action === 'editPoints') {
      const [id] = selection.ids;
      if (id !== undefined && pointer.editPoints(id)) syncSelection();
      return;
    }
    const [id] = selection.ids;
    if (id === undefined) return;
    if (action === 'closeLine') closeLine(history, id);
    else openLine(history, id);
    commit();
  }

  function commit() {
    // A gesture or command that changed nothing (a click, a selection) is not
    // an edit: it must not mark the document unsaved or wake autosave.
    const changed = published !== history.current;
    // Undo can remove a selected element; its id must not stay selected.
    selection.retain(history.current.elements.map((e) => e.id));
    published = history.current;
    syncSelection();
    if (!changed) return;
    // Find on the Canvas follows what is drawn: its matches and count stay true.
    if (canvasFinding) refreshCanvasFind();
    canvasChanged();
    doc.touch();
    autosave.changed();
  }

  // The opened scene's version and unknown top-level keys travel back with
  // the elements, so a save keeps what a newer bava wrote.
  const currentScene = () => sceneToSave(doc.sceneExtra, history.current.elements);

  // Search across the Space (File ▸ Search): the open page is searched as it
  // is on screen, unsaved words and drawing included.
  let searchOpen = $state(false);
  let searchReturn: HTMLElement | null = null;
  /** The open page as searched and read: as it is on screen, unsaved words and drawing included. */
  const openAsOnScreen = () => (openRel && doc.isOpen ? { path: openRel, source: docPane?.markdown() ?? doc.source, scene: currentScene() } : null);
  const spaceSearch = createSearch({
    search: (query, open) => space.search(query, open),
    open: openAsOnScreen,
  });

  async function openSearch() {
    // Search takes over from the command palette, the keys given back first.
    if (paletteOpen) closePalette();
    if (!space.root) {
      // A page on its own: search needs its folder opened as a Space first.
      const path = doc.path;
      if (!path || !(await confirm(t('media.needsSpace.title'), t('search.needsSpace.body'), t('tree.openAsSpace')))) return;
      if (!(await openSpace(path.replace(/[\\/][^\\/]*$/, ''), true))) return;
    }
    searchReturn = document.activeElement instanceof HTMLElement ? document.activeElement : null;
    searchOpen = true;
  }

  /** The palette closed without opening anything: the keys go back where they were. */
  function closeSearch() {
    searchOpen = false;
    spaceSearch.reset();
    searchReturn?.focus();
    searchReturn = null;
  }

  // The command palette (⇧⌘P): every menu command that can run now, by name.
  let paletteOpen = $state(false);
  let paletteQuery = $state('');
  let paletteHighlighted = $state(0);
  // Recent commands, kept for the session only.
  const recentCommands = createRecent();
  let recentIds = $state<string[]>([]);
  let paletteReturn: HTMLElement | null = null;

  function openPalette() {
    // Not over Search or an open dialog: the palette would sit outside its
    // keys, and give them back to the wrong place.
    if (paletteOpen || searchOpen || document.querySelector('[data-scope="dialog"][data-part="content"][data-state="open"]')) return;
    paletteReturn = document.activeElement instanceof HTMLElement ? document.activeElement : null;
    paletteQuery = '';
    paletteHighlighted = 0;
    paletteOpen = true;
  }

  /** The palette closed: the keys go back where they were. */
  function closePalette() {
    paletteOpen = false;
    paletteReturn?.focus();
    paletteReturn = null;
  }

  /**
   * Run a command from the palette where focus was before it opened, as its
   * menu item would: once the palette is gone from the page and focus is
   * back, so an Edit command never acts on the palette's own field.
   */
  async function runFromPalette(id: string) {
    recentCommands.add(id);
    recentIds = recentCommands.ids;
    closePalette();
    await tick();
    void dispatcher.dispatch({ id });
  }

  async function openHit(hit: SearchHit) {
    searchOpen = false;
    spaceSearch.reset();
    searchReturn = null;
    if (hit.kind === 'folder') {
      await revealFolder(hit.path);
      return;
    }
    if (!(await showPage(hit.path))) return;
    if (hit.best.where === 'document') {
      if (!view.showsDocument) view.setMode('both');
      await tick();
      docPane?.openFind(false, hit.best.word, hit.best.occurrence);
    } else if (hit.best.where === 'canvas') {
      if (!view.showsCanvas) view.setMode('both');
      await tick();
      openCanvasFind(hit.best.word, hit.best.element);
    }
  }

  // ---- find on the Canvas --------------------------------------------------
  let canvasFinding = $state(false);
  let canvasQuery = '';
  let canvasFindPage: string | null = null;
  let canvasFindFocus = $state.raw<{ field: 'find' | 'replace'; at: number; text?: string }>({ field: 'find', at: 0 });
  let canvasFound = $state({ count: 0, index: -1 });
  let canvasMatches: string[] = [];

  /** Select a match and bring it into view. */
  function showCanvasMatch(index: number) {
    const element = history.current.elements.find((each) => each.id === canvasMatches[index]);
    if (!element) return;
    selection.clear();
    selection.click(element.id);
    syncSelection();
    viewport.panToShow(rotatedBounds(element), { width: canvasHostEl?.clientWidth ?? 0, height: canvasHostEl?.clientHeight ?? 0 });
    applyView();
    canvasFound = { count: canvasMatches.length, index };
  }

  /** Find on the Canvas: outline every match, starting at `from` (an element's id) or the first. */
  function canvasFind(text: string, from?: string) {
    canvasQuery = text;
    canvasMatches = findOnCanvas(history.current.elements, text);
    canvas.setFindMatches(canvasMatches);
    if (canvasMatches.length === 0) {
      canvasFound = { count: 0, index: -1 };
      return;
    }
    showCanvasMatch(Math.max(0, from ? canvasMatches.indexOf(from) : 0));
  }

  /** The scene changed: the matches again, the current one kept where it still matches. */
  function refreshCanvasFind() {
    const current = canvasMatches[canvasFound.index];
    canvasMatches = findOnCanvas(history.current.elements, canvasQuery);
    canvas.setFindMatches(canvasMatches);
    canvasFound = { count: canvasMatches.length, index: current ? canvasMatches.indexOf(current) : -1 };
  }

  function stepCanvasFind(by: number) {
    if (canvasMatches.length === 0) return;
    showCanvasMatch((canvasFound.index + by + canvasMatches.length) % canvasMatches.length);
  }

  /** Opens find on the Canvas; with `text`, filled with it and at `from`'s match. */
  function openCanvasFind(text?: string, from?: string) {
    canvasFinding = true;
    canvasFindPage = openRel;
    canvasFindFocus = { field: 'find', at: canvasFindFocus.at + 1, text };
    if (text !== undefined) canvasFind(text, from);
  }

  function closeCanvasFind() {
    canvasFinding = false;
    canvasQuery = '';
    canvasMatches = [];
    canvas.setFindMatches([]);
    canvasFound = { count: 0, index: -1 };
    // The canvas takes no focus of its own: it holds the keys when nothing
    // else does, so leaving the bar's field gives them back to it.
    (document.activeElement as HTMLElement | null)?.blur?.();
  }

  // Another page, or the Canvas hidden: its find closes, as its matches were
  // of what is no longer shown.
  $effect(() => {
    const page = openRel;
    const shown = view.showsCanvas;
    untrack(() => {
      if (canvasFinding && (!shown || page !== canvasFindPage)) closeCanvasFind();
    });
  });

  /** A folder search found: the Files tree shown, the folder unfolded and its row brought into view. */
  async function revealFolder(path: string) {
    // A tag filter would hide the folder's row: the whole tree is shown.
    chosenTags = [];
    showFiles();
    await showInTree(path);
    await space.expand(path);
    revealing = { path, at: revealing.at + 1 };
  }
  let revealing = $state.raw<{ path: string; at: number }>({ path: '', at: 0 });

  const autosave = createAutosave({
    settings: () => ({ mode: settingsState.autosave, delayMs: settingsState.autosaveDelayMs }),
    document: doc,
    save: async () => redrawAfterSave(await doc.save(currentScene())),
  });

  // Go refuses to quit or close the window while this is true, and asks the
  // page to settle the work first (`app:quit`).
  $effect(() => {
    void QuitService.SetUnsaved(doc.dirty);
  });

  // Settling unsaved work before quitting. A second quit while it asks quits
  // anyway, so a page that cannot answer never keeps bava open.
  let quitting = false;
  async function quitWhenSettled() {
    if (quitting) {
      void QuitService.Quit();
      return;
    }
    quitting = true;
    // A page still waiting would ask over the quit question and cancel it.
    waiting = null;
    let quit = false;
    try {
      quit = await fileActions.quit({ autosave: settingsState.autosave !== 'off' });
    } finally {
      quitting = false;
      // Go asks again at the next quit only once told bava stays open.
      void (quit ? QuitService.Quit() : QuitService.Stay());
    }
  }

  // A prompt waiting for an answer, and the resolver its caller awaits.
  let prompt = $state.raw<{ kind: PromptKind; resolve: (choice: Choice) => void } | null>(null);

  function ask(kind: PromptKind): Promise<Choice> {
    // One question at a time: one asked over another (Open while the quit
    // question is up) cancels the first, so whatever waited on it ends.
    prompt?.resolve('cancel');
    return new Promise((resolve) => {
      prompt = { kind, resolve };
    });
  }

  function answer(choice: string) {
    const pending = prompt;
    prompt = null;
    pending?.resolve(choice as Choice);
  }

  // Loading a document is not an edit: history starts over, so undo after
  // New or Open cannot bring the previous document's shapes back.
  function loadScene(elements: unknown[]) {
    sceneLoads += 1;
    // A line half drawn, a drag or a marquee belonged to the page before:
    // dropped, nothing of it committed into this one.
    pointer.drop();
    canvas.setMarquee(null);
    canvas.setSnapGuides([]);
    canvas.setReadout(null);
    canvas.setErasing(new Set(), []);
    canvas.setBindingCandidates([]);
    history.reset({ elements: elements as never });
    selection.clear();
    syncSelection();
    published = history.current;
    canvasChanged();
  }

  /** The canvas history starting from before the AI's change: ⌘Z takes it back. */
  function startCanvasFrom(elements: unknown[]) {
    const now = history.current.elements;
    history.reset({ elements: elements as never });
    history.mutate((draft) => {
      draft.elements = structuredClone(now) as never;
    }, 'ai');
    published = history.current;
    canvasChanged();
  }

  /**
   * A save asked for by hand that Go refused (it answered, and wrote nothing)
   * says why in the status bar; otherwise the page stays unsaved with no word.
   * Autosave calls the document directly and pauses with its own notice.
   */
  function toldIfRefused<T extends { conflict: boolean; saved: boolean }>(outcome: T): T {
    if (!outcome.saved && !outcome.conflict && doc.error) notify(doc.error);
    return outcome;
  }

  const fileActions = createFileActions({
    document: {
      get path() {
        return doc.path;
      },
      get dirty() {
        return doc.dirty;
      },
      open: async (path) => {
        const result = await doc.open(path);
        if (result.stale) return result;
        // The page on screen stays, so the user is told why nothing changed.
        if (result.error) notify(result.error);
        // An open a newer one overtook leaves the canvas as it is.
        else loadScene(result.scene.elements ?? []);
        return result;
      },
      save: async (scene, options) => redrawAfterSave(toldIfRefused(await doc.save(scene, options))),
      saveAs: async (path, scene) => toldIfRefused(await doc.saveAs(path, scene)),
      close: () => {
        doc.close();
        loadScene([]);
      },
      reset: () => {
        doc.reset();
        loadScene([]);
        autosave.resume();
      },
      reload: async () => {
        const result = await doc.reload();
        if (result && !result.error) {
          loadScene(result.scene.elements ?? []);
          // The disk's version is the page now: nothing is left in conflict.
          autosave.resume();
        }
        return result;
      },
    },
    ask,
    currentScene,
    hold: () => autosave.hold(),
    chooseSavePath: async () => {
      const chosen = await FileService.ChooseFileToSave('untitled.md');
      return chosen.path || null;
    },
  });

  // The open Space, and the last one, reopened at launch.
  const LAST_SPACE_KEY = 'bava.lastSpace';
  // Spaces that failed to open this session, or whose folder is not there:
  // the start screen and switcher mark them, and choosing one finds it again.
  let missingSpaces = $state.raw<string[]>([]);
  let lostSpaces = $state.raw<string[]>([]);
  const cannotOpen = $derived([...missingSpaces, ...lostSpaces]);

  // Asked again whenever the recent Spaces change; an answer for a list
  // that has since changed is dropped.
  $effect(() => {
    const paths = recents.entries.filter((entry) => entry.kind === 'space').map((entry) => entry.path);
    let current = true;
    void space.reachable(paths).then(
      (ok) => {
        if (current) lostSpaces = paths.filter((_, i) => !ok[i]);
      },
      () => {
        if (current) lostSpaces = [];
      },
    );
    return () => {
      current = false;
    };
  });

  /**
   * A recent Space bava cannot open: the folder dialog where it last was;
   * the folder chosen opens, and takes the old entry's place if it moved.
   */
  async function findAgain(path: string) {
    const chosen = await space.chooseFolder(t('space.findAgain'), path);
    if (!chosen.path) return;
    if (chosen.path !== path) recents.remove(path);
    missingSpaces = missingSpaces.filter((each) => each !== path);
    lostSpaces = lostSpaces.filter((each) => each !== path);
    await openSpace(chosen.path);
  }

  /** A recent Space chosen: opened, or found again when bava cannot. */
  function openRecentSpace(path: string) {
    if (cannotOpen.includes(path)) void findAgain(path);
    else void openSpace(path);
  }

  function rememberLastSpace(root: string | null) {
    try {
      if (root) localStorage.setItem(LAST_SPACE_KEY, root);
      else localStorage.removeItem(LAST_SPACE_KEY);
    } catch {
      // A convenience: launch shows the start screen instead.
    }
  }

  // The open page relative to its Space, or null for no page or a loose one.
  const openRel = $derived(doc.path ? space.relative(doc.path) : null);
  // A page the AI holds is read-only for the user: document and canvas.
  const openHeld = $derived(claims.holds(openRel));
  // So is a page whose canvas could not be read: saving it would replace the
  // canvas block with an empty one.
  const openReadOnly = $derived(openHeld || doc.canvasError !== '');
  $effect(() => {
    history.hold(openReadOnly);
    docPane?.setHeld(openReadOnly);
  });
  // Where the open page's images and videos load from: its Space, or the
  // folder of a page opened on its own.
  const mediaPlace = $derived.by(() => {
    if (!doc.path) return null;
    if (space.root && openRel !== null) return { root: space.root, here: openRel };
    const at = Math.max(doc.path.lastIndexOf('/'), doc.path.lastIndexOf('\\'));
    const folder = doc.path.slice(0, at);
    // A page at the root of a disk: the root keeps its separator (`/`, `C:\`).
    const root = folder === '' || /^[A-Za-z]:$/.test(folder) ? doc.path.slice(0, at + 1) : folder;
    return { root, here: doc.path.slice(at + 1) };
  });

  /** Page opens asked so far: a Space whose tree is read after one leaves that page be. */
  let pageOpensAsked = 0;

  /**
   * Open a folder as a Space, closing the page first, and reopen its last
   * page. The Space already open is only shown in Files. With `keepPage`,
   * the loose page open now stays open and becomes the Space's page instead.
   * With `quiet`, a folder that cannot be opened is only marked missing,
   * without a message.
   */
  async function openSpace(dir: string, keepPage = false, quiet = false): Promise<boolean> {
    if (!keepPage && space.root !== null && dir === space.root) {
      // The Space already open: nothing closes or reloads, so the page keeps
      // its undo history and a name being typed in Files is not lost. What
      // waits or loads to take its place is dropped; a page of its own still opens.
      if (waiting && space.relative(waiting.path) === null) waiting = null;
      showFiles();
      return true;
    }
    const pagesBefore = pageOpensAsked;
    const mine = askFor(dir);
    const at = await turnOf(mine);
    if (at === null) return false;
    if (!keepPage) {
      if (doc.isOpen && !(await fileActions.close())) {
        if (waiting === mine) waiting = null;
        return false;
      }
      loadScene([]);
    }
    const error = await space.open(at, (read) => turnToShow(mine, read));
    if (error === null) return false;
    // One that could not be opened waits no more.
    if (waiting === mine) waiting = null;
    if (error) {
      if (!missingSpaces.includes(at)) missingSpaces = [...missingSpaces, at];
      if (!quiet) notify(error);
      return false;
    }
    missingSpaces = missingSpaces.filter((path) => path !== at);
    recents.add(space.root!, 'space');
    rememberLastSpace(space.root);
    const kept = keepPage && doc.path ? space.relative(doc.path) : null;
    if (kept !== null) {
      space.rememberPage(kept);
      await showInTree(kept);
      return true;
    }
    // A page opened while the Space's tree was read is the one wanted; reading
    // the last page again would put the file back over what was done on it
    // since. So is whatever was asked for since and still waits or loads.
    const last = space.lastPage;
    if (last && !waiting && pageOpensAsked === pagesBefore) await openPath(space.absolute(last));
    return true;
  }

  /**
   * Every way of opening a page ends here: the menu, recents, the tree.
   * Resolves true when the page asked for is the one open, at a new path if
   * it moved meanwhile; false too when something asked for later took its turn.
   */
  async function openPath(asked: string): Promise<boolean> {
    pageOpensAsked += 1;
    if (recents.kindOf(asked) === 'space') {
      await openSpace(asked);
      return false;
    }
    const path = await turnToOpen(asked);
    if (path === null || !(await fileActions.open(path))) return false;
    recents.add(path, 'file');
    autosave.resume();
    const rel = space.relative(path);
    if (rel === null) {
      // A page on its own: no Space around it.
      space.close();
      rememberLastSpace(null);
      return doc.path === path;
    }
    space.rememberPage(rel);
    await showInTree(rel);
    return doc.path === path;
  }

  /** A page of the Space shown, chosen in the tree or for a place on it: opened, unless it is the one open. Resolves as `openPath` does. */
  async function showPage(rel: string): Promise<boolean> {
    const path = space.absolute(rel);
    if (openRel === null || openRel !== space.relative(movedAlready(path))) return openPath(path);
    // The open page is the one wanted now, not what waits to replace it.
    waiting = null;
    return true;
  }

  /** Open every folder a page is in, so its row shows. */
  async function showInTree(rel: string) {
    const parts = folderOf(rel).split('/').filter(Boolean);
    for (let i = 1; i <= parts.length; i += 1) await space.expand(parts.slice(0, i).join('/'));
  }

  // A new row is named in the tree, so the tree must be showing.
  function showFiles() {
    if (!view.showsFiles) view.toggleFiles();
    if (view.filesFolded) view.toggleFilesFolded();
  }

  async function openFile() {
    const chosen = await FileService.ChooseFileToOpen();
    if (chosen.path) await openPath(chosen.path);
  }

  // New Space: a name, and the place its folder is made in, which starts
  // beside the Space open now or the last one opened.
  let newSpaceOpen = $state.raw(false);
  let newSpaceLocation = $state.raw('');

  function openNewSpace() {
    const near = space.root ?? recents.spaces[0]?.path ?? '';
    newSpaceLocation = near ? near.replace(/[\\/][^\\/]*$/, '') : '';
    newSpaceOpen = true;
  }

  async function chooseNewSpaceLocation() {
    const chosen = await space.chooseFolder(t('space.chooseLocation'));
    if (chosen.error) notify(chosen.error);
    else if (chosen.path) newSpaceLocation = chosen.path;
  }

  /**
   * Makes the Space; a refusal goes back to the dialog, which shows it beside
   * the name. The dialog awaits this, so a call that fails outright answers
   * the same way rather than rejecting.
   */
  async function createNewSpace(name: string): Promise<string | null> {
    try {
      const made = await space.create(newSpaceLocation, name);
      if (made.error) return made.error;
      newSpaceOpen = false;
      await openSpace(made.root);
      return null;
    } catch (error) {
      void report(error, 'new-space');
      return t('space.newFailed');
    }
  }

  async function chooseSpace() {
    const chosen = await space.chooseFolder(t('space.open'));
    if (chosen.error) notify(chosen.error);
    else if (chosen.path) await openSpace(chosen.path);
  }

  async function afterSave(saved: boolean) {
    if (!saved) return;
    // A save by hand settles whatever paused autosave.
    autosave.resume();
    if (doc.path) recents.add(doc.path, 'file');
    await space.refresh();
  }

  /** ⌘N: a page beside the open one in a Space, else an untitled one. */
  async function newPage() {
    if (space.root) {
      showFiles();
      space.beginNew('page', folderOf(openRel));
    } else if (await fileActions.create()) loadScene([]);
  }

  function newFolder() {
    if (!space.root) return;
    showFiles();
    space.beginNew('folder', folderOf(openRel));
  }

  // The Space's templates, read when it opens and after any is changed.
  let templates = $state.raw<TemplateRef[]>([]);

  async function refreshTemplates() {
    const read = await space.templates();
    if (read) templates = read;
  }

  $effect(() => {
    void space.root;
    untrack(() => void refreshTemplates());
  });

  /** Add's and a folder's New page from template submenu, or none with no templates. */
  const fromTemplate = $derived(templateMenu(templates, t('tree.newFromTemplate')));

  /** A page from a template: named in the tree first, starting with the template's name. */
  function startFromTemplate(path: string, folder: string) {
    const template = templates.find((each) => each.path === path);
    if (!template) return;
    showFiles();
    space.beginNew('page', folder, { name: template.name, template: path });
  }

  /** A template's text and canvas, read for the place a page or template made from it lands. */
  async function contentFor(template: string, target: string): Promise<PageContent | null> {
    const opened = await FileService.Open(space.absolute(template));
    if (opened.error || opened.canvasError) {
      // Made from a canvas that cannot be read, the copy would have none.
      notify(opened.error || t('file.canvasUnreadable'));
      return null;
    }
    return { source: movedText(opened.source, template, target), scene: opened.scene };
  }

  // Save as template: the page's text and canvas, held while its name and group are asked.
  // A new template has no page behind it; it opens to be edited once saved.
  let savingTemplate = $state.raw<{ page: string | null; name: string; content: PageContent; refusal: string | null } | null>(null);

  /** The page's text and canvas: the open one as it is now, another from its file. */
  async function pageContent(page: string): Promise<PageContent | null> {
    if (page === openRel) {
      const source = docPane?.currentMarkdown() ?? doc.source;
      return { source, scene: currentScene() };
    }
    const opened = await FileService.Open(space.absolute(page));
    if (opened.error || opened.canvasError) {
      notify(opened.error || t('file.canvasUnreadable'));
      return null;
    }
    return { source: opened.source, scene: opened.scene };
  }

  /** Asks for a template's name and group, saving the page as one; a loose page is asked to become a Space first. */
  async function saveAsTemplate(page: string | null) {
    if (page === null) {
      if (!doc.path || !(await embedIO.offerSpace())) return;
      page = openRel;
      if (page === null) return;
    }
    const content = await pageContent(page);
    if (!content) return;
    savingTemplate = { page, name: pageTitle(page) ?? page, content, refusal: null };
  }

  async function saveTemplateAs(name: string, group: string) {
    const saving = savingTemplate;
    if (!saving) return;
    const target = `.bava/templates/${group ? `${group}/` : ''}${name}.md`;
    const content = saving.page === null ? saving.content : { source: movedText(saving.content.source, saving.page, target), scene: saving.content.scene };
    let saved = await space.saveTemplate(group, name, content, false);
    if (saved.taken) {
      if (!(await confirm(t('templates.replace.title').replace('{name}', name), t('templates.replace.body'), t('templates.replace.confirm')))) return;
      saved = await space.saveTemplate(group, name, content, true);
    }
    if (saved.error) {
      savingTemplate = { ...saving, refusal: saved.error };
      return;
    }
    savingTemplate = null;
    await refreshTemplates();
    if (saving.page === null) await editTemplate(saved.path);
    else notify(t('templates.saved').replace('{name}', name));
  }

  // The Templates dialog, and the template being edited in the main area.
  let templatesOpen = $state.raw(false);
  const editingTemplate = $derived.by(() => {
    if (!openRel?.startsWith('.bava/templates/')) return null;
    const parts = openRel.slice('.bava/templates/'.length).replace(/\.md$/i, '').split('/');
    return parts.length === 2 ? { group: parts[0], name: parts[1] } : { group: '', name: parts[0] };
  });

  function openTemplates() {
    if (!space.root) return;
    templatesOpen = true;
    void refreshTemplates();
  }

  function newTemplate() {
    templatesOpen = false;
    savingTemplate = { page: null, name: '', content: { source: '', scene: sceneToSave({}, []) }, refusal: null };
  }

  /** A template opened in the main area like a page, under its bar; never in the Files tree. */
  async function editTemplate(path: string) {
    templatesOpen = false;
    const at = await turnToOpen(space.absolute(path));
    if (at !== null && (await fileActions.open(at))) autosave.resume();
  }

  /** Done: the template closed, its changes saved as a page's are, and the dialog back. */
  async function doneWithTemplate() {
    if (doc.dirty && !(await fileActions.save())) return;
    if (!(await fileActions.close())) return;
    loadScene([]);
    openTemplates();
  }

  /** A template renamed, moved or duplicated; the open one, or one waiting to open, follows its file. */
  async function changeTemplate(op: { kind: 'renameTemplate' | 'moveTemplate' | 'duplicateTemplate'; path: string; name?: string; folder?: string }) {
    const result = await space.apply(op, { refresh: false });
    if (result.error) {
      notify(result.error);
      return;
    }
    if (op.kind !== 'duplicateTemplate') {
      if (waiting) waiting.path = movedPath(waiting.path, op.path, result.path);
      if (openRel === op.path) doc.moved(space.absolute(result.path));
    }
    await refreshTemplates();
  }

  async function deleteTemplate(path: string) {
    const template = templates.find((each) => each.path === path);
    if (!template || !(await confirm(t('templates.delete.title').replace('{name}', template.name), t('templates.delete.body'), t('templates.delete.confirm'), true))) return;
    if (openRel === path) {
      if (!(await fileActions.close())) return;
      loadScene([]);
    }
    const result = await space.apply({ kind: 'deleteTemplate', path }, { refresh: false });
    if (result.error) notify(result.error);
    await refreshTemplates();
  }

  async function commitNew(name: string) {
    const kind = space.pending?.kind;
    const naming = space.pending;
    let content: PageContent | undefined;
    if (naming?.template) {
      const read = await contentFor(naming.template, (naming.folder ? `${naming.folder}/${name.trim()}.md` : `${name.trim()}.md`));
      if (!read) return;
      content = read;
    }
    const made = await space.commitNew(name, content);
    if (made.error) {
      notify(made.error);
      return;
    }
    if (kind === 'page') await openPath(space.absolute(made.path));
  }

  // One rename, move or Trash at a time, the user's and the AI's, a rename of
  // the Space itself included: each rewrites links from the Space as its own
  // move left it, and the AI's lock check sees the Space as its move will find
  // it.
  let relocating: Promise<void> = Promise.resolve();

  function queued<T>(work: () => Promise<T>): Promise<T> {
    const next = relocating.then(work);
    // A failed one never stops those after it.
    relocating = next.then(
      () => {},
      () => {},
    );
    return next;
  }

  /**
   * Resolves once no rename, move or Trash is under way, those asked for
   * meanwhile included, whether they worked or not. Work in the queue never
   * waits for it, or it would wait for itself.
   */
  async function relocationsDone(): Promise<void> {
    let last: Promise<void>;
    do {
      last = relocating;
      await last;
    } while (last !== relocating);
  }

  // The page, template or Space waiting to open, by its path as it is now: it
  // follows renames and moves as the open page does. Only the last asked for
  // waits; null when nothing does. A Space waits until it shows, while its
  // folder is read too, so whatever finds another here was asked for before it.
  let waiting: { path: string } | null = null;
  // The rename or move whose file has moved while the tree still shows it at
  // its old path.
  let unshown: { from: string; to: string } | null = null;

  /** A page's path after something in the Space moved from `from` to `to`; the same when that did not move it. */
  function movedPath(path: string, from: string, to: string): string {
    const rel = space.relative(path);
    const moved = rel === null ? null : followMove(rel, from, to);
    return moved === null ? path : space.absolute(moved);
  }

  /** Where a page is whose file has moved while the tree still shows it at its old path. */
  const movedAlready = (path: string) => (unshown ? movedPath(path, unshown.from, unshown.to) : path);

  /** Something asked for: it takes the place of whatever waited. */
  function askFor(path: string): { path: string } {
    const mine = { path: movedAlready(path) };
    waiting = mine;
    return mine;
  }

  /**
   * Whatever replaces the open page, a page, a template or another Space,
   * waits here until `relocationsDone`: a page read before its links are
   * rewritten shows the old ones, and the page left would keep them. Resolves
   * where the one asked for is by then, or null when something was asked for
   * after it: that one opens, and this one stops before it asks about unsaved
   * changes or closes anything.
   */
  async function turnOf(mine: { path: string }): Promise<string | null> {
    await relocationsDone();
    return waiting === mine ? mine.path : null;
  }

  /** A page's or template's turn: from then on the document drops it for a later one. */
  async function turnToOpen(path: string): Promise<string | null> {
    const at = await turnOf(askFor(path));
    if (at !== null) waiting = null;
    return at;
  }

  /**
   * Another Space, its folder read at `read`, takes its turn once more before
   * it shows: a rename, move or Trash asked for while it was read is for the
   * Space shown until then, and would go on in this one. It waits on when it
   * moved meanwhile, as it is read again there.
   */
  async function turnToShow(mine: { path: string }, read: string): Promise<string | null> {
    const at = await turnOf(mine);
    if (at === read) waiting = null;
    return at;
  }

  /** A rename or move in the tree; the open page follows its file. */
  function relocate(op: { kind: 'rename' | 'move'; path: string; name?: string; folder?: string; index?: number }): Promise<Relocated> {
    return queued(() => relocateNow(op));
  }

  /** The user's own rename or move: an AI move it touches can no longer be taken back with ⌘Z. */
  async function userRelocate(op: { kind: 'rename' | 'move'; path: string; name?: string; folder?: string; index?: number }) {
    aiMoves.userTouched(op.path);
    const moved = await relocate(op);
    if (!moved.error) aiMoves.userTouched(moved.path);
  }

  /** The user's own Trash, in turn with renames and moves. */
  function userTrash(path: string) {
    aiMoves.userTouched(path);
    return queued(() => trashPath(path));
  }

  async function relocateNow(op: { kind: 'rename' | 'move'; path: string; name?: string; folder?: string; index?: number }): Promise<Relocated> {
    const rel = openRel;
    // Nothing may write to the old path once the file has moved.
    const release = rel && within(rel, op.path) ? await autosave.hold() : () => {};
    try {
      const result = await space.apply(op, {
        // The page follows its file before the tree is re-read.
        before: (outcome) => {
          recents.renamePrefix(space.absolute(op.path), space.absolute(outcome.path));
          space.followMove(op.path, outcome.path);
          if (space.root) before.moved(space.root, op.path, outcome.path);
          unshown = { from: op.path, to: outcome.path };
          if (waiting) waiting.path = movedPath(waiting.path, op.path, outcome.path);
          const moved = rel ? followMove(rel, op.path, outcome.path) : null;
          if (!moved) return;
          doc.moved(space.absolute(moved));
          space.rememberPage(moved);
        },
      }).finally(() => (unshown = null));
      if (result.error) {
        notify(result.error);
        return { path: op.path, error: result.error, repaired: 0, unplaced: [] };
      }
      const links = result.path !== op.path ? await relinkAfter([{ from: op.path, to: result.path }], rel) : { repaired: 0, unplaced: [] };
      await docPane?.refreshLinks();
      return { path: result.path, error: '', ...links };
    } finally {
      release();
    }
  }

  /**
   * After pages moved, every page's links follow them: the open page's in the
   * editor, as an edit; the others read with the Document's own reader and
   * written back only if unchanged since they were read. `open` is the open
   * page's path before the move.
   */
  async function relinkAfter(moves: Move[], open: string | null): Promise<{ repaired: number; unplaced: string[] }> {
    try {
      if (open) docPane?.followMoves(open, moves);
      const pages = await space.index(true);
      if (!pages) {
        notify(t('links.missedSpace'));
        return { repaired: 0, unplaced: [] };
      }
      const { edits, unplaced } = relinkEdits(pages, moves, open);
      const written = edits.length > 0 ? await space.apply({ kind: 'relink', edits }, { refresh: false }) : { missed: [], error: '' };
      const missed = written.error ? edits.map((e) => e.path) : (written.missed ?? []);
      const notPlaced = [...new Set([...missed, ...unplaced])];
      const message = linksMissedMessage(notPlaced);
      if (message) notify(message);
      return { repaired: edits.length - missed.length, unplaced: notPlaced };
    } catch (error) {
      void report(error, 'relink');
      notify(t('links.missedSpace'));
      return { repaired: 0, unplaced: [] };
    }
  }

  /** Follows a link from the open page: a heading on it, the browser, another page or a file. */
  async function followLink(href: string) {
    if (!doc.path) return;
    const inSpace = space.root !== null && openRel !== null;
    const folder = doc.path.replace(/[\\/][^\\/]*$/, '');
    const action = inSpace ? followAction(openRel!, href) : followBeside(href);
    if (!action) return;
    if (action.kind === 'anchor') {
      docPane?.goToAnchor(action.anchor);
    } else if (action.kind === 'external') {
      void Browser.OpenURL(action.url);
    } else if (action.kind === 'file') {
      if (inSpace) await revealPath(action.path);
    } else {
      await openPath(inSpace ? space.absolute(action.path) : joinFile(folder, action.path));
      await tick();
      if (action.anchor) docPane?.goToAnchor(action.anchor);
    }
  }

  async function trashPath(path: string): Promise<string> {
    // The open page, or the folder it is in, goes to the Trash closed.
    if (openRel && within(openRel, path)) {
      if (!(await fileActions.close())) return t('ai.organise.notClosed');
      loadScene([]);
      space.rememberPage(null);
    }
    const root = space.root;
    const result = await space.apply({ kind: 'trash', path });
    if (result.error) notify(result.error);
    else {
      recents.removePrefix(space.absolute(path));
      if (root) before.forgetWithin(root, path);
    }
    if (trashOpen) await refreshTrash();
    await docPane?.refreshLinks();
    return result.error ?? '';
  }

  async function duplicatePath(path: string) {
    // The copy is made from disk, so unsaved edits are saved into it first.
    if (openRel === path && doc.dirty && !(await fileActions.save())) return;
    const result = await space.apply({ kind: 'duplicate', path });
    if (result.error) notify(result.error);
  }

  async function revealPath(path = '') {
    const error = await space.reveal(path);
    if (error) notify(error);
  }

  // The tree's right-click menu, and a rename it asks for.
  // The Files header's menu: a page or a folder beside the open page.
  let filesMenuAt = $state.raw<{ x: number; y: number } | null>(null);
  let treeMenuAt = $state.raw<{ path: string | null; anchor: { x: number; y: number } } | null>(null);
  let renameRequest = $state.raw<string | null>(null);
  const treeMenuKind = $derived.by(() => {
    const path = treeMenuAt?.path;
    if (!path) return null;
    return space.rows.find((row) => row.entry.path === path)?.entry.kind ?? null;
  });

  /**
   * What a Files menu starts that names something in the tree, run once the
   * menu has closed: its close gives focus back to what opened it, which
   * would take it from the field and end the naming at once.
   */
  let afterMenu: (() => void) | null = null;
  function runAfterMenu() {
    const run = afterMenu;
    afterMenu = null;
    run?.();
  }

  function onTreeMenu(id: string) {
    const target = treeMenuAt?.path ?? null;
    // Read before the menu's target is cleared: the kind is worked out from it.
    const kind = treeMenuKind;
    treeMenuAt = null;
    const folder = target === null ? '' : kind === 'folder' ? target : folderOf(target);
    if (id.startsWith(TEMPLATE_ITEM)) {
      afterMenu = () => startFromTemplate(id.slice(TEMPLATE_ITEM.length), folder);
      return;
    }
    switch (id) {
      case 'tree.newPage':
        afterMenu = () => space.beginNew('page', folder);
        break;
      case 'tree.newFolder':
        afterMenu = () => space.beginNew('folder', folder);
        break;
      case 'tree.rename':
        afterMenu = () => (renameRequest = target);
        break;
      case 'tree.duplicate':
        if (target) void duplicatePath(target);
        break;
      case 'tree.reveal':
        void revealPath(target ?? '');
        break;
      case 'tree.trash':
        if (target) void userTrash(target);
        break;
      case 'tree.saveTemplate':
        if (target) void saveAsTemplate(target);
        break;
      case 'tree.export':
        if (target && kind === 'folder') void openSpaceExport(target);
        else if (target) void openPageExport(target);
        break;
      case 'tree.importFiles':
      case 'tree.importFolder':
        if (target && kind === 'folder') void openImport(id === 'tree.importFiles' ? 'files' : 'folder', target);
        break;
    }
  }

  // The Trash dialog.
  let trashOpen = $state.raw(false);
  let trashItems = $state.raw<TrashEntry[]>([]);
  let trashSize = $state.raw(0);

  async function refreshTrash() {
    const list = await space.trash();
    if (list.error) notify(list.error);
    trashItems = list.items ?? [];
    trashSize = list.size;
  }

  async function openTrash() {
    if (!space.root) return;
    trashOpen = true;
    await refreshTrash();
  }

  async function restoreItem(id: string) {
    const item = trashItems.find((entry) => entry.id === id);
    const result = await space.apply({ kind: 'restore', id });
    if (result.error) notify(result.error);
    // An attachment whose name was taken meanwhile comes back numbered: pages still reach the other.
    else if (item?.kind === 'attachment' && result.path && result.path !== item.path) {
      notify(t('media.restoredAs').replace('{name}', result.path.slice(result.path.lastIndexOf('/') + 1)));
    }
    await refreshTrash();
    await docPane?.refreshLinks();
    await refreshMedia();
  }

  async function deleteItem(id: string) {
    const item = trashItems.find((entry) => entry.id === id);
    const name = item ? (pageTitle(item.path) ?? item.path) : '';
    if (!(await confirm(t('trash.confirmDelete.title').replace('{name}', name), t('trash.confirmDelete.body')))) return;
    const result = await space.apply({ kind: 'deleteForever', id });
    if (result.error) notify(result.error);
    await refreshTrash();
  }

  async function emptyTrash() {
    if (!(await confirm(t('trash.confirmEmpty.title'), t('trash.confirmEmpty.body')))) return;
    const result = await space.apply({ kind: 'emptyTrash' });
    if (result.error) notify(result.error);
    await refreshTrash();
  }

  // A yes-or-no question: for what cannot be undone, or (`yes`) what else it asks.
  let confirming = $state.raw<{ title: string; body: string; yes: string; danger: boolean; resolve: (yes: boolean) => void } | null>(null);
  /** Asks first; `danger` draws the answer for something that cannot be undone in red. */
  function confirm(title: string, body: string, yes = t('trash.confirm'), danger = false): Promise<boolean> {
    return new Promise((resolve) => {
      confirming = { title, body, yes, danger, resolve };
    });
  }

  /**
   * Adds images and videos to the open page: copied into the Space's
   * attachments, then put where they were dropped (`at`) or at the caret. A
   * page opened on its own first offers to open its folder as a Space.
   */
  async function addMediaFiles(files: MediaFile[], at?: { x: number; y: number }) {
    if (!doc.path) return;
    await addMedia(files, { ...attaching(), insert: (names) => docPane?.insertMedia(names, at) });
    await refreshMedia();
  }

  /** How a file joins the Space's attachments; a page opened on its own first offers to open its folder as a Space. */
  function attaching() {
    return {
      inSpace: () => space.root !== null && openRel !== null,
      offerSpace: async () => {
        const path = doc.path;
        if (!path || !(await confirm(t('media.needsSpace.title'), t('media.needsSpace.body'), t('tree.openAsSpace')))) return false;
        return openSpace(path.replace(/[\\/][^\\/]*$/, ''), true);
      },
      attach: async (file: MediaFile) => {
        const result = await space.apply('path' in file ? { kind: 'attach', source: file.path } : { kind: 'attachData', data: file.data }, { refresh: false });
        return result.error ? { error: result.error } : { name: result.name ?? '' };
      },
      notify,
    };
  }

  /**
   * Adds pictures to the canvas: attached as the page attaches them, then
   * placed side by side, their row centred on `at`. Anything not a picture
   * stays out, and the status bar says so.
   */
  async function addPicturesToCanvas(files: MediaFile[], at: { x: number; y: number }) {
    if (!doc.path) return;
    const pictureFiles = files.filter((file) => !('path' in file) || isPictureName(file.path));
    if (pictureFiles.length < files.length) notify(t('canvas.onlyPictures'));
    let names: string[] = [];
    await addMedia(pictureFiles, { ...attaching(), insert: (attached) => (names = attached) });
    if (names.length > 0) await placePictures(names, at);
    await refreshMedia();
  }

  /** A picture's own size, from the Space; 0 by 0 when it cannot be read. */
  async function pictureSize(name: string): Promise<{ w: number; h: number }> {
    const root = space.root;
    if (!root) return { w: 0, h: 0 };
    try {
      const image = await loadPicture(pictureAddress(root, name));
      return { w: image.naturalWidth, h: image.naturalHeight };
    } catch {
      return { w: 0, h: 0 };
    }
  }

  /** Attachments placed on the canvas, side by side, their row centred on `at`: one undo step. */
  async function placePictures(names: string[], at: { x: number; y: number }) {
    const sizes = await Promise.all(names.map(pictureSize));
    let x = 0;
    const row = names.map((name, i) => {
      const placed = placedPicture(name, sizes[i], { x: 0, y: 0 });
      const moved = { ...placed, x, y: -placed.h / 2 };
      x += placed.w + PASTE_OFFSET;
      return moved;
    });
    // An attachment seen missing before it arrived is looked for again.
    names.forEach((name) => pictures.forget(name));
    canvasCommands.pasteElements(row, at);
    commit();
    syncSelection();
  }

  /** The middle of the canvas on screen, in the scene: where a picked picture lands. */
  function viewMiddle(): { x: number; y: number } {
    return viewport.screenToScene({ x: (canvasHostEl?.clientWidth ?? 0) / 2, y: (canvasHostEl?.clientHeight ?? 0) / 2 });
  }

  /** Canvas ▸ Picture and the + panel: pictures picked from the computer, in the middle of the view. */
  async function insertPicture() {
    if (!canvasShown()) return;
    const chosen = await FileService.ChooseMedia('image');
    if (chosen.error) notify(chosen.error);
    const paths = chosen.paths ?? [];
    if (paths.length > 0) await addPicturesToCanvas(paths.map((path) => ({ path })), viewMiddle());
  }

  // Canvas embeds: what each embed on the page watches to redraw, the picker,
  // and how a frame's picture is read, drawn and written.
  let canvasWatchers: (() => void)[] = [];
  const canvasChanged = () => canvasWatchers.forEach((watch) => watch());
  let framePicker = $state.raw<{ at: { left: number; top: number; bottom: number }; groups: Awaited<ReturnType<typeof frameGroups>> } | null>(null);

  /** Another page's canvas, from its file; null when it cannot be read. */
  async function readScene(page: string): Promise<SceneData | null> {
    if (!space.root) return null;
    const result = await FileService.Open(space.absolute(page));
    return result.error || result.canvasError ? null : { elements: (result.scene.elements ?? []) as unknown as SceneElement[] };
  }

  /** A frame's picture in the theme bava has now; another page's code coloured on its own. */
  async function pictureOf(scene: SceneData, frame: string): Promise<Blob | null> {
    let runs = codeRuns.all();
    if (scene !== history.current) {
      const own = createCodeRuns();
      await own.update(scene);
      runs = own.all();
    }
    // Only the pictures the frame shows.
    const pictures = await picturesData(space.root, frameArea(scene, frame)?.elements ?? []);
    return framePicture(scene, frame, { theme: theme.resolved, codeRuns: runs, pictures }).catch((error: unknown) => {
      void report(error, 'embed-picture');
      return null;
    });
  }

  const embedIO: EmbedIO = {
    here: () => (space.root ? openRel : null),
    inSpace: () => space.root !== null && openRel !== null,
    offerSpace: async () => {
      const path = doc.path;
      if (!path || !(await confirm(t('media.needsSpace.title'), t('media.needsSpace.body'), t('tree.openAsSpace')))) return false;
      return openSpace(path.replace(/[\\/][^\\/]*$/, ''), true);
    },
    pages: async () => {
      const pages = await space.index(true);
      if (!pages) return null;
      const now = docPane?.currentMarkdown() ?? null;
      return pages.filter((page) => !page.unreadable).map((page) => (page.path === openRel && now !== null ? { ...page, text: now } : page));
    },
    scene: async (page) => (page === openRel ? history.current : readScene(page)),
    picture: pictureOf,
    save: async (name, data, replace) => {
      const result = await space.apply({ kind: 'savePicture', name, data: base64(await data.arrayBuffer()), replace }, { refresh: false });
      return result.error ? { error: result.error } : { name: result.name ?? name };
    },
    insert: (attrs) => docPane?.insertEmbed(attrs),
    notify,
  };

  /** How the page's embeds draw, watch the canvas and open their frame. */
  const embedContext = {
    draw: async (frame: string) => {
      const blob = await pictureOf(history.current, frame);
      return blob ? URL.createObjectURL(blob) : null;
    },
    watchCanvas: (redraw: () => void) => {
      canvasWatchers = [...canvasWatchers, redraw];
      return () => void (canvasWatchers = canvasWatchers.filter((watch) => watch !== redraw));
    },
    holds: async (page: string, frame: string) => {
      const scene = await readScene(page);
      return scene?.elements.some((element) => element.id === frame && element.type === 'frame') ?? false;
    },
    open: (frame: string, page: string | null) => void openEmbed(frame, page),
  };

  /** `/` Embed frame: the picker at the caret, once the page is in a Space. */
  async function pickFrame(at: { left: number; top: number; bottom: number }) {
    if (!embedIO.inSpace() && !(await embedIO.offerSpace())) return;
    const groups = await frameGroups(embedIO, {
      thumb: async (scene, frame) => {
        const blob = await pictureOf(scene, frame);
        return blob ? URL.createObjectURL(blob) : null;
      },
    });
    framePicker = { at, groups };
  }

  function closeFramePicker() {
    for (const group of framePicker?.groups ?? []) for (const frame of group.frames) if (frame.thumb) URL.revokeObjectURL(frame.thumb);
    framePicker = null;
  }

  /** A frame embedded in the open page: from the picker, or the canvas's right-click. */
  async function embedPicked(frame: string, page: string | null) {
    closeFramePicker();
    await embedFrame(frame, page, embedIO);
    await refreshMedia();
  }

  /** The selected frame embedded in the page: shown beside the canvas when it was hidden. */
  async function embedSelectedFrame() {
    const [id] = selection.ids;
    if (id === undefined) return;
    if (view.mode === 'canvas') {
      view.setMode('both');
      await tick();
    }
    await embedPicked(id, null);
  }

  /**
   * An embed clicked: its frame's page opened if it is another, the canvas
   * shown beside the page, and the frame selected and brought into view.
   */
  async function openEmbed(frame: string, page: string | null) {
    if (page !== null && !(await showPage(page))) return;
    if (view.mode === 'document') view.setMode('both');
    await tick();
    const element = history.current.elements.find((each) => each.id === frame && each.type === 'frame');
    if (!element) return;
    selection.clear();
    selection.click(element.id);
    syncSelection();
    viewport.panToShow(element, { width: canvasHostEl?.clientWidth ?? 0, height: canvasHostEl?.clientHeight ?? 0 });
    applyView();
  }

  /** A save of the open page draws again every picture any page embeds of its frames, unless nothing changed. */
  let picturesDrawn: { page: string; scene: SceneData; theme: string } | null = null;
  function redrawAfterSave<T extends { saved: boolean }>(outcome: T): T {
    // The tags a save may have changed, where they are shown.
    if (outcome.saved && (chosenTags.length > 0 || tagsDialog !== null || tagFilterAt !== null)) void refreshTags();
    const page = space.root ? openRel : null;
    const scene = history.current;
    const drawn = picturesDrawn;
    if (outcome.saved && page && !(drawn && drawn.page === page && drawn.scene === scene && drawn.theme === theme.resolved)) {
      picturesDrawn = { page, scene, theme: theme.resolved };
      void redrawPictures(page, scene, embedIO)
        .then(refreshMedia)
        .catch((error: unknown) => {
          void report(error, 'embed-redraw');
          notify(t('embed.redrawFailed'));
        });
    }
    return outcome;
  }

  // Media: the Space's attachments, and the pages that use each, read again
  // when the Space opens and after anything is added, renamed or trashed.
  let mediaList = $state.raw<MediaItem[]>([]);
  // Whether every page was read: until then no file is called unused.
  let mediaUsageKnown = $state.raw(false);
  let mediaDialogOpen = $state.raw(false);
  let mediaReads = 0;

  // ---- export as a Markdown zip ----------------------------------------------
  // A page, or the Space or one of its folders: what the zip will hold, from
  // Go, beside the dialog's Export.
  type ZipExport = {
    kind: 'page' | 'space';
    page: string;
    target: string;
    folders: string[];
    plan: { files: ZipFile[]; error: string } | null;
    scope?: ZipScope;
    /** A page's PDF: the page drawn for printing, once drawn. */
    pdf?: PagePdf | null;
    /** A page outside a Space: a PDF alone, of the page at this file. */
    loose?: string;
    /** A folder's or the Space's PDF: its first page, for the preview. */
    preview?: SpacePreview | null;
    /** How far its pages are drawn, once Export PDF is pressed. */
    drawing?: { done: number; total: number } | null;
    /** How far its zip is written, once Export zip is pressed. */
    writing?: { done: number; total: number } | null;
    /** The pages being printed into its PDF, once drawn. */
    printing?: number | null;
  };
  type SpacePreview = { page: { html: string; css: string; widthPx: number } | null; canvas: null };
  let zipExport = $state<ZipExport | null>(null);

  /**
   * The scope of the zip the dialog shows, with the attachments its pages
   * use; or why it cannot be known (Media could not be listed).
   */
  async function zipScope(e: ZipExport): Promise<ZipScope | string> {
    if (e.kind === 'space' && e.target === '') return { kind: 'space', path: '', attachments: [] };
    const root = space.root;
    const listed = root ? await SpaceService.Attachments(root) : null;
    if (listed?.error) return spaceMessage(listed);
    const pages = (await space.index(true)) ?? [];
    const paths = e.kind === 'page' ? [e.page] : pages.map((p) => p.path).filter((p) => p.startsWith(`${e.target}/`));
    const attachments = attachmentsFor(listed?.attachments ?? [], pages, paths);
    return e.kind === 'page' ? { kind: 'page', path: e.page, attachments } : { kind: 'folder', path: e.target, attachments };
  }

  async function planZip() {
    const e = zipExport;
    if (!e) return;
    const scope = await zipScope(e);
    const plan = typeof scope === 'string' ? { files: [], error: scope } : await space.zipPlan(scope);
    // Only the dialog still showing this choice takes the answer; Export
    // writes the very scope the preview showed.
    if (zipExport && sameExport(zipExport, e)) zipExport = { ...zipExport, plan, scope: typeof scope === 'string' ? undefined : scope };
  }

  /**
   * Whether two states are the same export: the zip's plan and the page's
   * drawing arrive apart, each into the state as it is by then.
   */
  function sameExport(a: ZipExport, b: ZipExport): boolean {
    return a.kind === b.kind && a.page === b.page && a.target === b.target && a.loose === b.loose;
  }

  /** An import, a zip or a PDF is under way: another waits until it is done. */
  function runBusy(): boolean {
    return Boolean(importing?.progress || zipExport?.writing || zipExport?.drawing) || zipExport?.printing != null;
  }

  /** Export a page: as a PDF or a Markdown zip; one on its own, as a PDF. */
  async function openPageExport(path: string | null = openRel) {
    if (runBusy()) return;
    if (!space.root) {
      const file = doc.path;
      if (!file) return;
      if (doc.dirty && !(await savedBeforeExport())) return;
      zipExport = { kind: 'page', page: file.replace(/^.*[\\/]/, ''), target: '', folders: [], plan: null, pdf: null, loose: file };
      await preparePdf();
      return;
    }
    if (!path) return;
    // An export holds the page as saved: the open page's last words are
    // saved first, and nothing is exported when they could not be.
    if (path === openRel && doc.dirty && !(await savedBeforeExport())) return;
    zipExport = { kind: 'page', page: path, target: '', folders: [], plan: null, pdf: null };
    await Promise.all([planZip(), preparePdf()]);
  }

  /** Saves the open page before an export; false, said, when it could not be. */
  async function savedBeforeExport(): Promise<boolean> {
    await save();
    if (!doc.dirty) return true;
    notify(t('export.unsaved'));
    return false;
  }

  // ---- import ------------------------------------------------------------------
  // Pages, a folder or a bava zip from disk into a folder of the Space: Go
  // plans and copies; the imported pages' addresses are then rewritten here,
  // with the page's own link reader, as moves are.
  type Importing = {
    sources: string[];
    /** What was picked, as the dialog's subtitle names it. */
    source: string;
    into: string;
    folders: string[];
    plan: { plan: ImportPlan | null; error: string } | null;
    progress: { done: number; total: number } | null;
  };
  let importing = $state.raw<Importing | null>(null);
  let runningImport: RunningImport | null = null;

  /** File ▸ Import, or a folder's Import: pick what comes in, then show what it brings into `into`. */
  async function openImport(pick: 'files' | 'folder', into = '') {
    if (!space.root || runBusy()) return;
    let sources: string[] = [];
    if (pick === 'files') {
      const chosen = await FileService.ChooseMedia('import');
      if (chosen.error) notify(chosen.error);
      sources = chosen.paths ?? [];
    } else {
      const chosen = await space.chooseFolder(t('import.chooseFolder'));
      if (chosen.error) notify(chosen.error);
      if (chosen.path) sources = [chosen.path];
    }
    if (sources.length === 0) return;
    const source = sources.length === 1 ? sources[0].replace(/^.*[\\/]/, '') : t('import.fromFiles').replace('{n}', String(sources.length));
    importing = { sources, source, into, folders: await space.allFolders(), plan: null, progress: null };
    await planImport();
  }

  async function planImport() {
    const asked = importing;
    if (!asked) return;
    const plan = await space.importPlan(asked.sources, asked.into);
    // A plan for a folder chosen before is dropped.
    if (importing === asked) importing = { ...asked, plan };
  }

  async function chooseImportInto(folder: string) {
    if (!importing || importing.progress) return;
    importing = { ...importing, into: folder, plan: null };
    await planImport();
  }

  async function runImport() {
    const asked = importing;
    if (!asked?.plan?.plan || asked.progress) return;
    // Another Space can be opened while this one is copied into, or while the
    // user is asked: what follows stays with this one.
    const { root, name } = space;
    importing = { ...asked, progress: { done: 0, total: asked.plan.plan.entries.length } };
    const running = space.startImport(asked.sources, asked.into);
    runningImport = running;
    const outcome = await running.done;
    runningImport = null;
    if (outcome.cancelled) {
      importing = null;
      notify(t('import.cancelled'));
      return;
    }
    if (!outcome.result || !root) {
      if (importing) importing = { ...importing, progress: null, plan: { plan: null, error: outcome.error } };
      return;
    }
    await addressImported(outcome.result, root);
    importing = null;
    await space.refresh();
    await Promise.all([refreshTemplates(), refreshMedia()]);
    void refreshTags();
    notify(t('import.done').replace('{place}', asked.into || name));
  }

  /** The files an import's pages show from outside it, waiting for the user's one answer. */
  let outsideAsked = $state.raw<{ files: string[]; resolve: (yes: boolean) => void } | null>(null);

  /**
   * Rewrites the addresses of the pages imported into the Space at `root`
   * where they must change. A picture from outside the import comes in only
   * once the user agrees.
   */
  async function addressImported(result: Imported, root: string) {
    try {
      const origins = result.plan.origins;
      await addressImport({ origins, pages: result.pages, attached: result.attached }, {
        read: async () => {
          const pages = await space.index(true, root);
          if (!pages) throw new Error('the pages of the Space could not be read');
          return new Map(pages.map((p) => [p.path, p.text]));
        },
        write: async (edits) => {
          const written = await space.apply({ kind: 'relink', edits }, { refresh: false, root });
          const message = linksMissedMessage(written.error ? edits.map((e) => e.path) : (written.missed ?? []));
          if (message) notify(message);
        },
        find: (paths) => space.importOutside(origins.map((origin) => origin.path), paths),
        ask: (files) => new Promise((resolve) => (outsideAsked = { files, resolve })),
        agree: (files) => space.agreeOutside(files),
        attach: async (file) => {
          const attached = await space.apply({ kind: 'attach', source: file }, { refresh: false, root });
          return attached.error ? null : (attached.name ?? null);
        },
      });
    } catch (error) {
      void report(error, 'import');
      notify(t('links.missedSpace'));
    }
  }

  /** Export the Space, or one of its folders. */
  async function openSpaceExport(folder = '') {
    if (!space.root || runBusy()) return;
    if (doc.dirty && !(await savedBeforeExport())) return;
    zipExport = { kind: 'space', page: '', target: folder, folders: await space.allFolders(), plan: null, preview: null };
    await Promise.all([planZip(), prepareSpacePreview()]);
  }

  async function chooseZipTarget(folder: string) {
    if (!zipExport) return;
    // A drawing under way stops: it was for the folder chosen before.
    zipExport = { ...zipExport, target: folder, plan: null, preview: null, drawing: null };
    await Promise.all([planZip(), prepareSpacePreview()]);
  }

  /** The save dialog, then the zip written where it was asked. */
  /** The zip being written, while Export Space shows how far it has got. */
  let runningZip: RunningZip | null = null;

  /** The save dialog, then the zip written where it was asked, counting, until done or cancelled. */
  async function writeZip() {
    const e = zipExport;
    if (!e?.scope || !space.root) return;
    const name = e.kind === 'page' ? zipName('page', e.page, '') : zipName(e.target ? 'folder' : 'space', e.target, space.name);
    const chosen = (await FileService.ChooseFileToSave(name)).path;
    if (!chosen) return;
    if (zipExport && sameExport(zipExport, e)) zipExport = { ...zipExport, writing: { done: 0, total: e.plan?.files.length ?? 0 } };
    const running = space.startExportZip(e.scope, chosen);
    runningZip = running;
    const outcome = await running.done;
    runningZip = null;
    if (outcome.cancelled) {
      zipExport = null;
      notify(t('export.zip.cancelled'));
      return;
    }
    if (outcome.error) {
      if (zipExport) zipExport = { ...zipExport, writing: null };
      notify(outcome.error);
      return;
    }
    zipExport = null;
    notify(t('export.done').replace('{name}', chosen.replace(/^.*[\\/]/, '')));
  }

  // ---- export a page as a PDF ------------------------------------------------
  // The page is drawn here, as the page draws it, and its Canvas through the
  // canvas's export; Go puts its fonts and pictures inside and prints it.
  type PagePdf = {
    offered: Include[];
    include: Include;
    page: { html: string; css: string; widthPx: number };
    canvas: PagePicture | null;
    /** What the PDF is made from: the folder, the page there, and its Canvas. */
    root: string;
    scene: SceneData;
    /** Its Canvas's code, coloured: the open page's own, or read for it. */
    runs: Record<string, Run[][]>;
  };

  /** Draws the page of the export being shown, for its PDF and its preview. */
  async function preparePdf() {
    const e = zipExport;
    if (!e) return;
    const file = e.loose ?? (space.root ? space.absolute(e.page) : null);
    if (!file) return;
    try {
      const read = await readForPdf(file);
      const place = e.loose ? (mediaPlace ?? { root: '', here: '' }) : { root: space.root ?? '', here: e.page };
      const [page, canvas] = await Promise.all([
        renderPage(read.markdown, { place, width: widthOf }),
        picturesData(place.root || null, read.scene.elements).then((pictures) =>
          pagePicture(read.scene, { theme: theme.resolved, codeRuns: read.runs, monoAdvance: codeMetrics().advance, fonts: canvasFonts(), pictures }),
        ),
      ]);
      const { offered, initial: include } = includeChoice(canvas !== null, read.open ? view.mode : 'document');
      const pdf: PagePdf = { offered, include, page: { ...page, css: pageCss() }, canvas, root: place.root, scene: read.scene, runs: read.runs };
      if (zipExport && sameExport(zipExport, e)) zipExport = { ...zipExport, pdf };
    } catch (error) {
      void report(error, 'export-pdf');
      if (zipExport && sameExport(zipExport, e)) notify(t('export.pdf.failed'));
    }
  }

  /** A page's width in bava, from its own setting, its Space's, the app's. */
  const widthOf = (own: PageWidth | undefined) => pageWidth(own, space.pageWidth, settingsState.pageWidth);

  /**
   * A page for its PDF: its Markdown and Canvas as they are now when it is
   * the open page, else as saved; its code coloured on its own.
   */
  async function readForPdf(file: string): Promise<{ markdown: string; scene: SceneData; runs: Record<string, Run[][]>; open: boolean }> {
    if (file === doc.path) return { markdown: docPane?.currentMarkdown() ?? '', scene: history.current, runs: codeRuns.all(), open: true };
    const read = await FileService.Open(file);
    // A canvas block that cannot be read still leaves the page's words.
    if (read.error) throw new Error(read.error);
    const scene = { elements: (read.scene.elements ?? []) as unknown as SceneElement[] };
    const own = createCodeRuns();
    await own.update(scene);
    return { markdown: read.source, scene, runs: own.all(), open: false };
  }

  // ---- export a folder or the Space as one PDF -------------------------------

  /** The pages the Space export would print, in the Files tree's order. */
  async function spacePages(): Promise<string[]> {
    return ((await space.index(false)) ?? []).map((p) => p.path);
  }

  /** Draws the first page of the folder or Space being exported, for the preview. */
  async function prepareSpacePreview() {
    const e = zipExport;
    if (!e || e.kind !== 'space' || !space.root) return;
    const first = spaceEntries(await spacePages(), e.target).find((entry) => !entry.folder);
    try {
      let preview: SpacePreview = { page: null, canvas: null };
      if (first) {
        const read = await readForPdf(space.absolute(first.path));
        const page = await renderPage(read.markdown, { place: { root: space.root, here: first.path }, width: widthOf });
        preview = { page: { ...page, css: pageCss() }, canvas: null };
      }
      if (zipExport && sameExport(zipExport, e)) zipExport = { ...zipExport, preview };
    } catch (error) {
      void report(error, 'export-pdf');
      if (zipExport && sameExport(zipExport, e)) zipExport = { ...zipExport, preview: { page: null, canvas: null } };
    }
  }

  /**
   * The save dialog, then every page drawn in turn, saying how far, and the
   * whole printed by Go as one PDF. Closing the dialog stops the drawing; a
   * page that cannot be read or drawn stops it too, and says which.
   */
  async function writeSpacePdf(choice: SpacePdfExport) {
    const e = zipExport;
    const root = space.root;
    if (!e || e.kind !== 'space' || !root) return;
    const title = e.target ? (e.target.split('/').pop() ?? e.target) : space.name;
    const chosen = (await FileService.ChooseFileToSave(`${title}.pdf`)).path;
    if (!chosen) return;
    const entries = spaceEntries(await spacePages(), e.target);
    const pages = entries.filter((entry) => !entry.folder);
    const themed = choice.dark ? 'dark' : 'light';
    const still = () => zipExport !== null && sameExport(zipExport, e);
    // Each page as drawn, by path; the styles go once, with the request.
    const drawn: Record<string, { document: { html: string; css: string; widthPx: number }; canvas: PagePicture | null }> = {};
    for (const [i, entry] of pages.entries()) {
      if (!still()) return;
      zipExport = { ...zipExport!, drawing: { done: i + 1, total: pages.length } };
      try {
        const read = await readForPdf(space.absolute(entry.path));
        const [page, canvas] = await Promise.all([
          renderPage(read.markdown, { place: { root, here: entry.path }, width: widthOf }),
          picturesData(root, read.scene.elements).then((pictures) =>
            pagePicture(read.scene, { theme: themed, codeRuns: read.runs, monoAdvance: codeMetrics().advance, fonts: canvasFonts(), pictures }),
          ),
        ]);
        drawn[entry.path] = { document: { ...page, css: '' }, canvas };
      } catch (error) {
        void report(error, 'export-pdf');
        if (still()) zipExport = { ...zipExport!, drawing: null };
        notify(t('export.pdf.pageUnreadable').replace('{name}', entry.title));
        return;
      }
    }
    if (!still()) return;
    const name = chosen.replace(/^.*[\\/]/, '');
    // The dialog stays, saying it prints, until the PDF is written or cancelled.
    zipExport = { ...zipExport!, drawing: null, printing: pages.length };
    const colours = withTheme(themed, (read) => ({ paper: read('--color-surface'), text: read('--color-text-primary'), ink: read('--color-text-muted') }));
    try {
      const run = newRun();
      runningPdf = { cancel: () => void SpaceService.Cancel(run) };
      const call = ExportService.SpacePDF(
        root,
        run,
        {
          setup: { ...choice.setup, paper: choice.setup.paper as BoundPaper },
          title,
          css: pageCss(),
          entries: entries.map((entry) => ({ ...entry, document: drawn[entry.path]?.document ?? null, canvas: drawn[entry.path]?.canvas ?? null })),
          dark: choice.dark,
          paper: colours.paper.trim(),
          text: colours.text.trim(),
          ink: colours.ink.trim(),
          numbers: choice.numbers,
        },
        chosen,
      );
      const result = await call.finally(() => (runningPdf = null));
      zipExport = null;
      if (result.code === 'cancelled') {
        notify(t('export.pdf.cancelled'));
        return;
      }
      if (result.code === 'page') {
        void report(new Error(result.error), 'export-pdf');
        const why = result.error.split(`${result.page}: `).slice(1).join(`${result.page}: `) || result.error;
        notify(t('export.pdf.pageFailed').replace('{name}', result.page.replace(/^.*\//, '').replace(/\.md$/i, '')).replace('{why}', why));
        return;
      }
      if (result.error) {
        notify(pdfMessage(result));
        return;
      }
      notify(t('export.done').replace('{name}', name));
    } catch (error) {
      zipExport = null;
      void report(error, 'export-pdf');
      notify(t('export.pdf.failed'));
    }
  }

  /** A Space's PDF being printed, while Export Space says so. */
  let runningPdf: { cancel(): void } | null = null;

  /** The canvas's fonts, as its export carries them. */
  function canvasFonts() {
    return { family: readRootVariable('--font-ui').trim() || 'Geist', monoFamily: readRootVariable('--font-mono').trim() || 'Geist Mono' };
  }

  /** The save dialog, then the page printed to a PDF where it was asked. */
  async function writePdf(choice: PdfExport) {
    const e = zipExport;
    const pdf = e?.pdf;
    if (!e || !pdf) return;
    const chosen = (await FileService.ChooseFileToSave(pdfName(e.page))).path;
    if (!chosen) return;
    const name = chosen.replace(/^.*[\\/]/, '');
    zipExport = null;
    notify(t('export.pdf.printing').replace('{name}', name));
    try {
      const themed = choice.dark ? 'dark' : 'light';
      const colours = withTheme(themed, (read) => ({ paper: read('--color-surface'), ink: read('--color-text-muted') }));
      const pictures = choice.include === 'document' ? {} : await picturesData(pdf.root || null, pdf.scene.elements);
      const canvas =
        choice.include === 'document'
          ? null
          : await pagePicture(pdf.scene, { theme: themed, codeRuns: pdf.runs, monoAdvance: codeMetrics().advance, fonts: canvasFonts(), pictures });
      const problem = await ExportService.PagePDF(pdf.root, {
        // The bound paper is an enum of the same names.
        setup: { ...choice.setup, paper: choice.setup.paper as BoundPaper },
        dark: choice.dark,
        paper: colours.paper.trim(),
        ink: colours.ink.trim(),
        numbers: choice.numbers,
        document: choice.include === 'canvas' ? null : pdf.page,
        canvas,
      }, chosen);
      if (problem.error) {
        notify(pdfMessage(problem));
        return;
      }
      notify(t('export.done').replace('{name}', name));
    } catch (error) {
      void report(error, 'export-pdf');
      notify(t('export.pdf.failed'));
    }
  }

  /** What to tell the user when a PDF was not made; the details go to the log. */
  function pdfMessage(problem: { error: string; code: string }): string {
    if (problem.code === 'notOpened') return t('export.pdf.notOpened');
    if (problem.code === 'unavailable') return t('export.pdf.unavailable');
    if (problem.code === 'setup') return t('export.pdf.noRoom');
    if (problem.code === 'nothing') return t('export.pdf.nothing');
    void report(new Error(problem.error), 'export-pdf');
    return t('export.pdf.failed');
  }

  /**
   * The Space's attachments and what is known of their use, read afresh: the
   * open page as it is now, saved or not. Null when the folder could not be
   * listed.
   */
  async function readMediaUsage(root: string): Promise<{ files: AttachmentFile[]; usage: ReturnType<typeof mediaUsage> } | null> {
    const listed = await SpaceService.Attachments(root);
    if (listed.error) return null;
    const files = listed.attachments ?? [];
    let pages = await space.index(true);
    const now = openRel !== null ? (docPane?.currentMarkdown() ?? null) : null;
    // The open page's canvas as it is now, which its Document's text does not hold.
    const shown = history.current.elements.flatMap((e) => (e.type === 'image' ? [e.file] : []));
    if (pages && now !== null) pages = pages.map((page) => (page.path === openRel ? { ...page, text: now, unreadable: false, pictures: shown } : page));
    return { files, usage: mediaUsage(files, pages) };
  }

  async function refreshMedia() {
    const root = space.root;
    const asked = (mediaReads += 1);
    if (!root) {
      mediaList = [];
      mediaUsageKnown = false;
      return;
    }
    const read = await readMediaUsage(root);
    if (asked !== mediaReads || space.root !== root) return;
    // A folder that could not be listed keeps the list shown.
    if (!read) {
      notify(t('media.readFailed'));
      return;
    }
    mediaList = read.usage.items;
    mediaUsageKnown = read.usage.known;
    // Files may have arrived: a picture shown missing is looked for again.
    pictures.retryMissing();
    loadPictures(history.current);
  }

  $effect(() => {
    void space.root;
    untrack(() => void refreshMedia());
  });

  /** Where a Media item's picture loads from: the image, or a video's poster; null for an icon. */
  function mediaThumb(item: MediaItem): string | null {
    const root = space.root;
    const name = item.kind === 'image' ? item.name : item.kind === 'video' ? item.poster : null;
    return root && name ? `/bava-file/?${new URLSearchParams({ root, path: `.bava/attachments/${name}` })}` : null;
  }

  /**
   * Folds or unfolds Files or Media. The side pane is laid out anew (split,
   * or stacked with one folded), so focus goes back to the fold button.
   */
  async function foldSection(section: 'files' | 'media') {
    if (section === 'files') view.toggleFilesFolded();
    else view.toggleMediaFolded();
    await tick();
    document.querySelector<HTMLElement>(`.files-fold[data-section="${section}"]`)?.focus();
  }

  /** An attachment to the Trash: asked first when pages use it, which then show it missing. */
  async function deleteMediaItem(item: MediaItem) {
    // Asked afresh: the list shown may be older than the pages.
    const read = space.root ? await readMediaUsage(space.root) : null;
    const now = read?.usage.items.find((entry) => entry.name === item.name);
    if (!read || !read.usage.known || !now || !now.unused) {
      const pages = (now ?? item).usedBy.map((page) => page.name).join(t('list.separator'));
      const body = read?.usage.known && pages ? t('media.confirmDelete.body').replace('{pages}', pages) : t('media.confirmDelete.unknown');
      if (!(await confirm(t('media.confirmDelete.title').replace('{name}', item.name), body))) return;
    }
    const result = await space.apply({ kind: 'trashAttachment', attachment: item.name }, { refresh: false });
    if (result.error) notify(result.error);
    await refreshMedia();
    if (trashOpen) await refreshTrash();
  }

  /** Every attachment no page uses, to the Trash, asked first with how many and how large. */
  async function trashUnusedMedia() {
    // Asked afresh, and only when every page could be read.
    const read = space.root ? await readMediaUsage(space.root) : null;
    if (!read || !read.usage.known) {
      notify(t('media.usageUnknown'));
      await refreshMedia();
      return;
    }
    const unused = read.usage.items.filter((item) => item.unused);
    if (unused.length === 0) {
      await refreshMedia();
      return;
    }
    const title = unused.length === 1 ? t('media.confirmUnused.one') : t('media.confirmUnused.title').replace('{count}', String(unused.length));
    const size = formatBytes(unused.reduce((sum, item) => sum + item.size, 0));
    if (!(await confirm(title, t('media.confirmUnused.body').replace('{size}', size), t('media.trashUnused')))) return;
    for (const item of unused) {
      const result = await space.apply({ kind: 'trashAttachment', attachment: item.name }, { refresh: false });
      if (result.error) notify(result.error);
    }
    await refreshMedia();
    if (trashOpen) await refreshTrash();
  }

  /** Files added to the Space's attachments without placing them on a page. */
  async function addToMedia() {
    const chosen = await FileService.ChooseMedia('file');
    if (chosen.error) notify(chosen.error);
    for (const path of chosen.paths ?? []) {
      const result = await space.apply({ kind: 'attach', source: path }, { refresh: false });
      if (result.error) notify(result.error);
    }
    await refreshMedia();
  }

  /** A paste with no text: the clipboard's image, when it holds one. */
  async function pasteImage() {
    const image = await FileService.ClipboardImage();
    if (image) await addMediaFiles([{ data: image }]);
  }

  /** A medium's new file, picked and attached; its name, or null. */
  async function replaceMedia(kind: 'image' | 'video' | 'file'): Promise<string | null> {
    const chosen = await FileService.ChooseMedia(kind);
    const path = chosen.paths?.[0];
    if (chosen.error) notify(chosen.error);
    if (!path) return null;
    const result = await space.apply({ kind: 'attach', source: path }, { refresh: false });
    if (result.error) notify(result.error);
    return result.error ? null : (result.name ?? null);
  }

  /**
   * A renamed attachment followed by every canvas showing it: the open one in
   * one undo step, the others in their files, written only if unchanged since
   * they were read.
   */
  async function renamePictures(from: string, to: string) {
    const shows = (e: SceneElement) => e.type === 'image' && e.file === from;
    if (history.current.elements.some(shows)) {
      history.mutate((draft) => {
        for (const element of draft.elements) if (shows(element)) (element as { file: string }).file = to;
      });
      commit();
    }
    const pages = await space.index(true);
    if (!pages) return;
    const others = pages.filter((page) => page.path !== openRel && canvasPictureFiles(page.text).includes(from));
    const edits = others.flatMap((page) => {
      const after = renamedPictures(page.text, from, to);
      return after === null ? [] : [{ path: page.path, before: page.text, after }];
    });
    // A canvas naming it in a way that could not be rewritten is missed, and said so.
    const unwritten = others.filter((page) => !edits.some((e) => e.path === page.path)).map((page) => page.path);
    const written = edits.length > 0 ? await space.apply({ kind: 'relink', edits }, { refresh: false }) : { missed: [], error: '' };
    const missed = written.error ? edits.map((e) => e.path) : (written.missed ?? []);
    const message = linksMissedMessage([...missed, ...unwritten]);
    if (message) notify(message);
  }

  /**
   * Renames an attachment, and every page's images and videos follow it.
   * Answers with Go's refusal, for the caller to show where it was asked; a
   * call that fails outright answers the same way rather than rejecting.
   */
  async function renameAttachment(name: string, next: string): Promise<string | null> {
    try {
      const result = await space.apply({ kind: 'renameAttachment', attachment: name, name: next }, { refresh: false });
      if (result.error) return result.error;
      const renamed = result.name ?? next;
      await relinkAfter([{ from: ATTACHMENTS + name, to: ATTACHMENTS + renamed }], openRel);
      await renamePictures(name, renamed);
      await refreshMedia();
      return null;
    } catch (error) {
      void report(error, 'rename-attachment');
      return t('media.renameFailed');
    }
  }

  /**
   * Opens what a card or an online video reaches: a web page in the browser,
   * a file of the opened folder in its own app (a program is shown instead).
   */
  async function openFromPage(href: string) {
    if (/^https?:\/\//i.test(href)) {
      void Browser.OpenURL(href);
      return;
    }
    const inside = mediaPlace ? resolveLink(mediaPlace.here, href)?.target : undefined;
    // A file outside the Space: Go asks for it once, then opens it.
    const target = inside ?? (mediaPlace ? outsideTarget(mediaPlace.here, href) : null);
    if (!mediaPlace || !target) return;
    // A page of the Space opens here, as a link to it does.
    if (inside && /\.md$/i.test(target)) {
      await followLink(href);
      return;
    }
    const error = await FileService.OpenFile(mediaPlace.root, target);
    // Go's words name the file, which is the user's content: not logged.
    if (error) notify(t('card.openFailed'));
  }

  async function chooseMedia(kind: 'image' | 'video' | 'file') {
    const chosen = await FileService.ChooseMedia(kind);
    if (chosen.error) notify(chosen.error);
    else if (chosen.paths?.length) await addMediaFiles(chosen.paths.map((path) => ({ path })));
  }

  // Taking a Space off the list: asked first, with the choice to delete its
  // .bava folder too; the open Space is closed first.
  let removing = $state.raw<{ name: string; missing: boolean; resolve: (answer: { remove: boolean; deleteData: boolean }) => void } | null>(null);

  async function removeSpace(path: string) {
    const name = path.replace(/[\\/]+$/, '').replace(/^.*[\\/]/, '');
    const missing = missingSpaces.includes(path);
    const answer = await new Promise<{ remove: boolean; deleteData: boolean }>((resolve) => {
      removing = { name, missing, resolve };
    });
    if (!answer.remove) return;
    if (space.root === path) {
      // A page of it still waiting to open goes with it.
      if (waiting && space.relative(waiting.path) !== null) waiting = null;
      if (doc.isOpen && !(await fileActions.close())) return;
      loadScene([]);
      space.close();
    }
    if (answer.deleteData) {
      const refusal = await space.deleteData(path);
      if (refusal) notify(refusal);
    }
    recents.removePrefix(path);
    // The folder grant kept for it goes too: bava may reach it again only when picked.
    void SpaceService.Forget(path);
    missingSpaces = missingSpaces.filter((each) => each !== path);
    let last: string | null = null;
    try {
      last = localStorage.getItem(LAST_SPACE_KEY);
    } catch {
      // Nothing to forget.
    }
    if (last === path) rememberLastSpace(null);
  }

  // Tags: the Space's pages read for them, the tags chosen to narrow the
  // tree, the tag list under the Files header, and the Tags dialog.
  let tagPages = $state.raw<PageText[]>([]);
  let chosenTags = $state.raw<string[]>([]);
  let tagFilterAt = $state.raw<{ left: number; top: number; bottom: number } | null>(null);
  let tagMenu = $state.raw<{ tag: string; anchor: { x: number; y: number } } | null>(null);
  // The tag the open menu acts on; kept past its close, which can come
  // before the choice made in it.
  let tagMenuFor: string | null = null;
  let tagMenuOffer = $state.raw<MenuNode[]>([]);
  let tagsDialog = $state.raw<{ renaming: string | null } | null>(null);
  let tagReads = 0;
  const tagUses = $derived(tagsIn(tagPages));
  const tagCounts = $derived(tagUses.map((use) => ({ tag: use.tag, count: use.pages.length })));

  /** The Space's pages read again for their tags, the open page as it is now. */
  async function refreshTags() {
    const asked = (tagReads += 1);
    if (!space.root) {
      tagPages = [];
      return;
    }
    const pages = await space.index(true);
    if (asked !== tagReads || !pages) return;
    const now = openRel !== null ? (docPane?.currentMarkdown() ?? null) : null;
    tagPages = pages.filter((page) => !page.unreadable).map((page) => (page.path === openRel && now !== null ? { ...page, text: now } : page));
  }

  // Another Space, or none: its tags read afresh, and no filter carried over.
  $effect(() => {
    void space.root;
    untrack(() => {
      chosenTags = [];
      void refreshTags();
    });
  });

  /** The tree's rows while tags are chosen: the pages with all of them, their folders opened. */
  const filteredTree = $derived(
    chosenTags.length === 0 ? null : filteredRows(tagPages, chosenTags, (folder) => space.folders[folder]?.map((entry) => entry.name)),
  );

  function toggleTag(tag: string) {
    chosenTags = chosenTags.includes(tag) ? chosenTags.filter((each) => each !== tag) : [...chosenTags, tag];
  }

  function openTagFilter(button: HTMLElement) {
    const box = button.getBoundingClientRect();
    tagFilterAt = { left: box.left, top: box.top, bottom: box.bottom };
    void refreshTags();
  }

  function openTagsDialog(renaming: string | null = null) {
    tagFilterAt = null;
    tagsDialog = { renaming };
    void refreshTags();
  }

  const listOfTags = (tags: string[]) => tags.join(t('list.separator'));

  /**
   * Each of `from` made `to` (or taken off, for null) on every page that has
   * it: the open page in its editor, the others written only if they still
   * read as they did. Delete and merge ask first.
   */
  async function changeTags(from: string[], to: string | null) {
    if (!space.root || from.length === 0) return;
    const count = pagesWith(tagUses, from);
    const pagesPhrase = count === 1 ? t('tags.pageCount.one') : t('tags.pageCount').replace('{count}', String(count));
    if (to === null) {
      const body = (from.length === 1 ? t('tags.delete.bodyOne') : t('tags.delete.body')).replace('{pages}', pagesPhrase);
      if (!(await confirm(t('tags.delete.title').replace('{tags}', listOfTags(from)), body, t('tags.delete.confirm'), true))) return;
    } else if (!(from.length === 1 && !tagUses.some((use) => use.tag === to))) {
      const title = t('tags.merge.title').replace('{tags}', listOfTags(from)).replace('{into}', to);
      if (!(await confirm(title, t('tags.merge.body').replaceAll('{into}', to).replace('{pages}', pagesPhrase), t('tags.merge.confirm')))) return;
    }
    const pages = await space.index(true);
    if (!pages) {
      notify(t('links.missedSpace'));
      return;
    }
    if (openRel !== null) docPane?.retagPage(from, to);
    const edits = tagEdits(pages.filter((page) => !page.unreadable), openRel, from, to);
    const written = edits.length > 0 ? await space.apply({ kind: 'relink', edits }, { refresh: false }) : { missed: [], error: '' };
    const missed = written.error ? edits.map((edit) => edit.path) : (written.missed ?? []);
    const locked = lockedWith(pages, from);
    if (missed.length > 0) notify(t('tags.missed').replace('{pages}', missed.map(pageTitle).join(t('list.separator'))));
    else if (locked.length > 0) notify(t('tags.locked').replace('{pages}', locked.map(pageTitle).join(t('list.separator'))));
    chosenTags = [...new Set(chosenTags.flatMap((tag) => (from.includes(tag) ? (to === null ? [] : [to]) : [tag])))];
    await refreshTags();
    await docPane?.refreshLinks();
  }

  function tagMenuItems(tag: string): MenuNode[] {
    const others = tagUses.filter((use) => use.tag !== tag).map((use) => ({ kind: 'item', id: `merge:${use.tag}`, label: use.tag, keys: '' }) satisfies MenuNode);
    return [
      { kind: 'item', id: 'rename', label: t('tags.renameItem'), keys: '' },
      ...(others.length > 0 ? [{ kind: 'submenu', id: 'merge', label: t('tags.mergeMenu'), items: others } satisfies MenuNode] : []),
      { kind: 'separator' },
      { kind: 'item', id: 'delete', label: t('tags.deleteItem'), keys: '' },
    ];
  }

  // Space settings.
  let spaceSettingsOpen = $state.raw(false);

  async function renameSpace(name: string) {
    const oldRoot = space.root;
    if (!oldRoot) return;
    const rel = openRel;
    // Nothing may write to the old path until the page knows its new one.
    const release = rel ? await autosave.hold() : () => {};
    try {
      // The old root is gone once this succeeds, so nothing re-reads it.
      const result = await space.apply({ kind: 'renameSpace', name }, { refresh: false });
      if (result.error) {
        notify(result.error);
        return;
      }
      const newRoot = result.root!;
      // The page follows at once, whether or not the Space reopens.
      if (rel && doc.path) doc.moved(newRoot + doc.path.slice(oldRoot.length));
      if (waiting && space.relative(waiting.path) !== null) waiting.path = newRoot + waiting.path.slice(oldRoot.length);
      space.carryTo(newRoot);
      before.renameSpace(oldRoot, newRoot);
      recents.renamePrefix(oldRoot, newRoot);
      rememberLastSpace(newRoot);
      const error = await space.open(newRoot);
      if (error) notify(error);
      else if (rel) space.rememberPage(rel);
    } finally {
      release();
    }
  }

  async function setSpacePageWidth(width: string) {
    const error = await space.setPageWidth(width);
    if (error) notify(error);
  }

  // Reopen the last Space at launch; a folder that is gone falls
  // back to the start screen, marked missing there, which says it all.
  void (async () => {
    let last: string | null;
    try {
      last = localStorage.getItem(LAST_SPACE_KEY);
    } catch {
      last = null;
    }
    if (!last) return;
    const opened = await openSpace(last, false, true);
    // Not when it gave way to another Space, which is the last one now.
    if (launchTarget(last, opened) === 'start' && space.root === null) rememberLastSpace(null);
  })();


  // With nothing open there is nothing to save.
  const save = async () => {
    if (doc.isOpen) await afterSave(await fileActions.save());
  };
  const saveAs = async () => {
    if (doc.isOpen) await afterSave(await fileActions.saveAs());
  };

  let canvasHostEl: HTMLDivElement | null = null;

  let labelEditor: LabelEditor | null = null;

  /**
   * Measure text as the stage draws it: in the element's own font, line by
   * line. A new text element has no font size yet, so it takes the defaults.
   */
  function measurerFor(element: SceneElement | null) {
    const font = paintFor(element ?? ({ type: 'text' } as SceneElement), readRootVariable).font;
    return (text: string) => measureFor(text, font);
  }

  /** Open the editor over a shape's label, a frame's label, or a text element. */
  function editElement(element: SceneElement) {
    if (!labelEditor) return;
    if (element.type === 'table' || element.type === 'class') {
      editTable(element);
      return;
    }
    const isText = element.type === 'text';
    const isArrow = element.type === 'arrow';
    const paint = paintFor(element, readRootVariable);
    // The box the stage draws the text in, so the field wraps and sits as the
    // text will be drawn.
    const lineWidth = canvasLineWidth(`${paint.font.size}px ${paint.font.family}`);
    // Text kept narrower than its lines (pasted, or made so) stays wrapped at
    // its width as it is edited, growing taller.
    const natural = isText ? longestLine((element as { text: string }).text, lineWidth) : 0;
    const wraps = isText && isWrapped(element.w, natural);
    const measure = wraps
      ? (value: string) => textSize(value, { w: element.w, natural }, paint.font, lineWidth)
      : measurerFor(element);
    // An arrow's label is typed where it is drawn: on its spot, at its wrap
    // width, turned with it.
    const field = isArrow ? arrowLabelField(element, paint, lineWidth) : null;
    const box = field ?? labelBox(element, parseFloat(readRootVariable('--size-label-inset')) || 0);
    const topLeft = viewport.sceneToScreen({ x: box.x, y: box.y });
    canvas.setEditing(element.id);
    labelEditor.open({
      value: isText ? (element as { text: string }).text : ((element as { label?: string }).label ?? ''),
      rect: { x: topLeft.x, y: topLeft.y, width: box.w * viewport.zoom, height: box.h * viewport.zoom },
      angle: field ? field.angle : angleOfElement(element),
      growCentred: field !== null,
      // An arrow's label is always centred on its path, whatever it stores.
      font: isArrow ? { ...paint.font, align: 'center', verticalAlign: 'middle' } : element.type === 'icon' ? { ...paint.font, align: 'center', verticalAlign: 'top' } : paint.font,
      opacity: paint.opacity,
      zoom: viewport.zoom,
      measure: isText ? onScreen(measure) : undefined,
      wraps,
      // A label's wrapped height on screen, for its vertical alignment; an
      // arrow's field is the label's own box, wrapped as the stage wraps it.
      textHeight: isText
        ? undefined
        : (value) => wrapLines(value, box.w, lineWidth, { breakWords: !isArrow }).length * paint.font.size * paint.font.lineHeight * viewport.zoom,
      onCommit: (value) => {
        canvas.setEditing(null);
        if (isText) commitText(history, element.id, value, measure);
        else if (element.type === 'icon') commitIconLabel(history, element.id, value, (label) => iconLabelSize(element, label, lineWidth, paint.font));
        else commitLabel(history, element.id, value, shapeLabelHeight);
        commit();
      },
    });
  }

  /** The field for an arrow's label, in scene space: where the stage draws the label. */
  function arrowLabelField(element: SceneElement, paint: ReturnType<typeof paintFor>, measure: (text: string) => number) {
    const drawn = smoothPoints(pathOf(('points' in element ? element.points : []) as number[], (element as { arrowType?: string }).arrowType), paint.tension);
    return labelField(element, drawn, paint.tension, paint.font, measure);
  }

  /**
   * Type into a table or class: its name on the first line, a row a line,
   * in the mono face its rows are drawn in. The field grows with the lines,
   * never narrower than the element.
   */
  function editTable(element: SceneElement & { name: string; rows: string }) {
    if (!labelEditor) return;
    const paint = paintFor(element, readRootVariable);
    const font = {
      ...paint.font,
      family: readRootVariable('--font-mono').trim(),
      size: parseFloat(readRootVariable('--text-code')) || paint.font.size,
      lineHeight: parseFloat(readRootVariable('--leading-code')) || paint.font.lineHeight,
      align: 'left' as const,
      verticalAlign: 'top' as const,
    };
    const widthOf = canvasLineWidth(`${font.size}px ${font.family}`);
    const line = font.size * font.lineHeight;
    const measure = (value: string) => {
      const lines = value.split('\n');
      return { width: Math.max(element.w, longestLine(value, widthOf) + 2 * TABLE_PAD), height: lines.length * line + TABLE_PAD };
    };
    const topLeft = viewport.sceneToScreen({ x: element.x, y: element.y });
    canvas.setEditing(element.id);
    labelEditor.open({
      value: tableText(element),
      rect: { x: topLeft.x, y: topLeft.y, width: element.w * viewport.zoom, height: element.h * viewport.zoom },
      angle: angleOfElement(element),
      font,
      opacity: paint.opacity,
      zoom: viewport.zoom,
      measure: onScreen(measure),
      onCommit: (value) => {
        canvas.setEditing(null);
        commitTable(history, element.id, value);
        commit();
      },
    });
  }

  /** Free text's size on screen: its scene measurement at the current zoom. */
  function onScreen(measure: (text: string) => { width: number; height: number }) {
    return (text: string) => {
      const size = measure(text);
      return { width: size.width * viewport.zoom, height: size.height * viewport.zoom };
    };
  }

  /** Place new text: nothing enters history until something is typed. */
  function placeText(point: { x: number; y: number }) {
    if (!labelEditor) return;
    const measure = measurerFor(null);
    const paint = paintFor({ type: 'text' } as SceneElement, readRootVariable);
    // By a free arrow end, decided now, so the field opens where the text
    // will land: its side the arrow points at on the tip.
    const end = freeEndAt(history.current, point, (parseFloat(readRootVariable('--size-point-hit')) || 0) / viewport.zoom);
    const placement = end ? endTextPlacement(history.current, end) : null;
    const line = paint.font.size * paint.font.lineHeight;
    const start = placement
      ? // The field grows rightward as it is typed into, so only its
        // vertical anchor can be honoured while typing; the text settles on
        // commit.
        { x: placement.at.x, y: placement.at.y - placement.anchor[1] * line }
      : point;
    const screen = viewport.sceneToScreen(start);
    labelEditor.open({
      value: '',
      rect: { x: screen.x, y: screen.y, width: 0, height: 0 },
      measure: onScreen(measure),
      font: paint.font,
      zoom: viewport.zoom,
      onCommit: (value) => {
        // By a free arrow end, the text is that end's, and the end attaches
        // to it; anywhere else, free text where it was clicked.
        const placed = end ? insertTextAtEnd(history, end, value, measure) : insertText(history, point, value, measure);
        if (placed) commit();
      },
    });
  }

  function editSelection() {
    const ids = selection.ids;
    if (ids.length !== 1) return;
    const element = history.current.elements.find((e) => e.id === ids[0]);
    if (element && (editableAt({ elements: [element] }, { x: element.x, y: element.y }, hitTolerance()) || element.type === 'frame')) {
      editElement(element);
    }
  }

  /** Push the viewport to the stage and the zoom readout. */
  function applyView() {
    // The editor sits over an element's old place; finish it before the view moves.
    labelEditor?.commit();
    canvas.setViewport({ zoom: viewport.zoom, pan: viewport.pan });
    zoom = viewport.zoom;
  }

  /** Zoom about a screen point; the canvas centre when none is given. */
  function zoomTo(next: number, around?: { x: number; y: number }) {
    const centre = around ?? {
      x: (canvasHostEl?.clientWidth ?? 0) / 2,
      y: (canvasHostEl?.clientHeight ?? 0) / 2,
    };
    viewport.zoomAt(centre, next);
    applyView();
  }

  /** Fit the view to elements as drawn, a margin round them; nothing to show, nothing moves. */
  function zoomToShow(all: SceneElement[]) {
    // An element of a type this version does not know is not drawn.
    const elements = all.filter(isKnown);
    if (elements.length === 0 || !canvasHostEl) return;
    labelEditor?.commit();
    const size = { width: canvasHostEl.clientWidth, height: canvasHostEl.clientHeight };
    if (!size.width || !size.height) return;
    viewport.fit(drawnBoundsOf(elements), size, parseFloat(readRootVariable('--size-fit-margin')) || 0);
    applyView();
  }

  /**
   * Edit commands arrive from the menu, not as key presses, so they go
   * wherever focus is: the source editor, a text field, or the canvas; and
   * nowhere when the canvas is hidden or a dialog has focus.
   */
  /**
   * The source editor with focus (the D2 diagram dialog's). An edit
   * command acts on the one the user is typing in, never on one they cannot see.
   */
  function focusedSource(): SourcePane | null {
    return SourcePane.containing(document.activeElement);
  }

  async function routeEdit(actions: {
    source: () => void | Promise<void>;
    /** The page's Document editor. */
    document: () => void | Promise<void>;
    field: () => void | Promise<void>;
    canvas: () => void | Promise<void>;
    /** The Files tree: only Undo means something there. */
    files?: () => void | Promise<void>;
    /** The editor over a code block, which keeps its own history. */
    code?: () => void | Promise<void>;
  }) {
    // Only Undo means something in the Files tree, and only with an AI move to take back.
    const target = editTarget(document.activeElement, { canvasVisible: canvasShown(), filesUndo: Boolean(actions.files) && aiMoves.size > 0 });
    if (target === 'none') return;
    // A code block's editor owns its keys; where a command has nothing
    // sensible to do there, it does nothing rather than reaching past it.
    const action = target === 'code' ? actions.code : target === 'files' ? actions.files : actions[target];
    await action?.();
  }

  // The system clipboard goes through Wails rather than the browser: webview
  // clipboard access differs per platform and asks permission on some.
  // The canvas keeps its own clipboard of scene elements.
  const clipboardHandlers = {
    copy: () =>
      routeEdit({
        source: () => systemClipboard.setText(focusedSource()?.selectedText() ?? ''),
        // The page keeps what it copied, so a paste back here is exact.
        document: () => systemClipboard.setText(docPane?.copySelection(doc.path) ?? ''),
        code: () => systemClipboard.setText(codeEditor?.selectedText() ?? ''),
        field: () => systemClipboard.setText(fieldSelection(document.activeElement)),
        canvas: async () => {
          if (canvasCommands.copy()) await copyShapes();
        },
      }),
    cut: () =>
      routeEdit({
        source: async () => {
          const editor = focusedSource();
          await systemClipboard.setText(editor?.selectedText() ?? '');
          editor?.replaceSelection('');
        },
        document: async () => {
          await systemClipboard.setText(docPane?.copySelection(doc.path) ?? '');
          docPane?.deleteSelection();
        },
        code: async () => {
          await systemClipboard.setText(codeEditor?.selectedText() ?? '');
          codeEditor?.replaceSelection('');
        },
        field: async () => {
          await systemClipboard.setText(fieldSelection(document.activeElement));
          document.execCommand('delete');
        },
        canvas: async () => {
          if (!canvasCommands.cut()) return;
          commit();
          await copyShapes();
        },
      }),
    paste: () =>
      routeEdit({
        source: async () => {
          // Chosen before the await: focus can move while the clipboard is read.
          const editor = focusedSource();
          const text = await systemClipboard.text();
          editor?.replaceSelection(text);
        },
        document: async () => {
          // Chosen before the await: another page can open while the clipboard is read.
          const page = doc.path;
          const text = await systemClipboard.text();
          // Shapes copied on a canvas have no form in the page.
          if (readCanvasClipboard(text)) notify(t('canvas.shapesPasteOnCanvas'));
          else if (text) docPane?.paste(text, page);
          else await pasteImage();
        },
        code: async () => codeEditor?.replaceSelection(await systemClipboard.text()),
        field: async () => void document.execCommand('insertText', false, await systemClipboard.text()),
        canvas: () => pasteOnCanvas(),
      }),
  };

  /**
   * Copy and Cut on the canvas also put the copied elements on the system
   * clipboard: a picture for other apps, holding the elements for bava.
   */
  function copyShapes(): Promise<void> {
    const elements = canvasCommands.copied;
    lastCopy = { elements: JSON.stringify(elements), scene: sceneLoads };
    copying = exporter
      .carrying(elements)
      .then((svg) => systemClipboard.setText(svg))
      .catch((error) => notify(error instanceof Error ? error.message : String(error)));
    return copying;
  }

  /** Where something pasted lands: under the pointer when it is over the canvas, else the view's middle. */
  function pasteSpot(): { x: number; y: number } {
    return (
      contextSpot ??
      pointerOnCanvas ??
      viewport.screenToScene({ x: (canvasHostEl?.clientWidth ?? 0) / 2, y: (canvasHostEl?.clientHeight ?? 0) / 2 })
    );
  }

  /**
   * Whether these are what was last copied or cut in this scene, their spot
   * in view: a copy and paste in one place.
   */
  function copiedHere(elements: SceneElement[]): boolean {
    if (lastCopy?.scene !== sceneLoads || lastCopy.elements !== JSON.stringify(elements)) return false;
    const box = drawnBoundsOf(elements);
    const a = viewport.screenToScene({ x: 0, y: 0 });
    const b = viewport.screenToScene({ x: canvasHostEl?.clientWidth ?? 0, y: canvasHostEl?.clientHeight ?? 0 });
    return box.x < b.x && box.x + box.w > a.x && box.y < b.y && box.y + box.h > a.y;
  }

  /**
   * Pasted shapes whose pictures this Space lacks: each attached from the
   * bytes the copied SVG carries, the elements renamed to the attachments.
   * Outside a Space, or with nothing carried, they are pasted as they are and
   * show missing.
   */
  async function withPicturesHere(shapes: SceneElement[], text: string): Promise<SceneElement[]> {
    const root = space.root;
    const files = new Set(shapes.flatMap((e) => (e.type === 'image' ? [e.file] : [])));
    if (!root || files.size === 0) return shapes;
    const carried = carriedPictures(text);
    const renamed: Record<string, string> = {};
    for (const file of files) {
      // Sent whenever carried, even under a name this Space has: a file with
      // the same bytes is reused, other bytes take a free name.
      if (!carried[file]) continue;
      const result = await space.apply({ kind: 'attachData', data: carried[file].base64, name: file }, { refresh: false });
      if (result.error) notify(result.error);
      else renamed[file] = result.name ?? file;
    }
    if (Object.keys(renamed).length > 0) void refreshMedia();
    return shapes.map((e) => (e.type === 'image' && e.file in renamed ? { ...e, file: renamed[e.file] } : e));
  }

  /**
   * Paste on the canvas reads the system clipboard: shapes bava copied, from
   * any window or page, or text from anywhere as one text element.
   */
  async function pasteOnCanvas() {
    // Chosen before the awaits: the pointer can move while the clipboard is read.
    const spot = pasteSpot();
    contextSpot = null;
    await copying;
    // A clipboard that cannot be read has nothing to paste.
    const text = await systemClipboard.text().catch(() => '');
    const shapes = readCanvasClipboard(text);
    if (shapes) {
      const here = await withPicturesHere(shapes, text);
      // In the page they were copied or cut from, their spot in view: beside it, as a copy.
      canvasCommands.pasteElements(here, copiedHere(shapes) ? undefined : spot);
    } else if (text.trim()) {
      const paint = paintFor({ type: 'text' } as SceneElement, readRootVariable);
      const widthOf = canvasLineWidth(`${paint.font.size}px ${paint.font.family}`);
      canvasCommands.pasteElements([pastedText(text, spot, paint.font, widthOf, PASTED_TEXT_WIDTH)], spot);
    } else {
      // No text: a picture, when the clipboard holds one.
      const image = await FileService.ClipboardImage().catch(() => '');
      if (image) await addPicturesToCanvas([{ data: image }], spot);
      return;
    }
    commit();
    syncSelection();
  }

  // Deprecated, but it is the only way to ask the browser to act on a plain
  // text field as if the key had been pressed.
  const fieldCommand = (name: string) => () => void document.execCommand(name);

  // A canvas command edits only a canvas on screen. Canvas shortcuts reach the
  // page whatever is showing, and committing marks the document changed: with
  // nothing open, that asked "save changes?" about a document that did not exist.
  const canvasEdit = (run: () => void) => () => {
    if (!canvasShown()) return;
    run();
    commit();
  };

  const handlers: CommandHandlers = {
    'app.about': () => {
      aboutOpen = true;
    },
    'app.settings': () => {
      settingsSection = undefined;
      settingsOpen = true;
    },
    'file.new': newPage,
    'file.newFolder': newFolder,
    'file.openSpace': chooseSpace,
    'file.open': openFile,
    'space.trash': openTrash,
    'space.templates': openTemplates,
    'file.spaceSettings': () => {
      if (space.root) spaceSettingsOpen = true;
    },
    'file.search': () => void openSearch(),
    'view.commandPalette': openPalette,
    'file.exportPage': () => void openPageExport(),
    'file.exportSpace': () => void openSpaceExport(),
    'file.importFiles': () => void openImport('files'),
    'file.importFolder': () => void openImport('folder'),
    'file.openRecent': async (path) => {
      if (path) await openPath(path);
    },
    'file.save': save,
    'file.saveAs': saveAs,
    'file.settings': () => {
      settingsSection = undefined;
      settingsOpen = true;
    },
    'file.export': () => exporter.open({ onlySelected: false }),
    'insert.d2Diagram': openD2DiagramDialog,
    'insert.picture': () => void insertPicture(),
    'insert.icon': () => openIconPicker(),

    'edit.undo': () =>
      routeEdit({
        source: () => focusedSource()?.undo(),
        document: () => docPane?.undo(),
        code: () => codeEditor?.undo(),
        field: fieldCommand('undo'),
        files: () => void aiMoves.undo(relocate),
        // Not mid-gesture, a line drawn by clicks included.
        canvas: () => {
          if (!pointer.holdsHistory) canvasEdit(canvasCommands.undo)();
        },
      }),
    'edit.redo': () =>
      routeEdit({
        source: () => focusedSource()?.redo(),
        document: () => docPane?.redo(),
        code: () => codeEditor?.redo(),
        field: fieldCommand('redo'),
        canvas: () => {
          if (!pointer.holdsHistory) canvasEdit(canvasCommands.redo)();
        },
      }),
    'edit.cut': clipboardHandlers.cut,
    'edit.copy': clipboardHandlers.copy,
    'edit.paste': clipboardHandlers.paste,
    'edit.selectAll': () =>
      routeEdit({
        source: () => focusedSource()?.selectAll(),
        document: () => docPane?.selectAll(),
        code: () => codeEditor?.selectAll(),
        field: fieldCommand('selectAll'),
        canvas: () => {
          // In point editing, Select All does nothing.
          if (pointer.selectAll()) return;
          canvasCommands.selectAll();
          syncSelection();
        },
      }),
    // Find: on the Canvas when it holds the keys (nothing else is focused, or
    // its own find bar is) or the Document is hidden; otherwise in the page.
    'edit.find': () => {
      if (!doc.isOpen) return;
      const focused = document.activeElement;
      const canvasHasKeys = !focused || focused === document.body || Boolean(focused.closest('.canvas-region'));
      const toCanvas = view.showsCanvas && (!view.showsDocument || canvasHasKeys);
      if (toCanvas) openCanvasFind();
      else if (view.showsDocument) docPane?.openFind();
    },
    'edit.replace': () => {
      if (doc.isOpen && view.showsDocument) docPane?.openFind(true);
    },
    'edit.delete': () =>
      routeEdit({
        source: fieldCommand('delete'),
        document: () => docPane?.deleteSelection(),
        field: fieldCommand('delete'),
        code: () => codeEditor?.deleteSelection(),
        canvas: () => {
          // In point editing, the selected points (none: nothing), as the key does.
          if (pointer.deletePoints()) {
            commit();
            return;
          }
          canvasEdit(canvasCommands.deleteSelection)();
        },
      }),

    'view.document': () => view.setMode('document'),
    'view.both': () => view.setMode('both'),
    'view.canvas': () => view.setMode('canvas'),
    'view.files': () => view.toggleFiles(),
    'view.ai': () => view.toggleAI(),
    'view.askAI': () => askAIAboutSelection(),
    'view.zoomIn': () => zoomTo(viewport.zoom * 1.2),
    'view.zoomOut': () => zoomTo(viewport.zoom / 1.2),
    'view.actualSize': () => zoomTo(1),
    'view.zoomToFit': () => zoomToShow(history.current.elements),
    'view.zoomToSelection': () => zoomToShow(history.current.elements.filter((e) => selectedIds.includes(e.id))),
    'view.theme.light': () => theme.set('light'),
    'view.theme.dark': () => theme.set('dark'),
    'view.theme.system': () => theme.set('system'),

    'tool.select': () => tools.activate('select'),
    'tool.rect': () => tools.activate('rect'),
    'tool.ellipse': () => tools.activate('ellipse'),
    'tool.arrow': () => tools.activate('arrow'),
    'tool.line': () => tools.activate('line'),
    'tool.pen': () => tools.activate('pen'),
    'tool.text': () => tools.activate('text'),
    'tool.frame': () => tools.activate('frame'),
    'tool.code': () => tools.activate('code'),
    'tool.table': () => tools.activate('table'),
    'tool.class': () => tools.activate('class'),
    'tool.eraser': () => tools.activate('eraser'),
    'tool.diamond': () => tools.activate('diamond'),
    'tool.cylinder': () => tools.activate('cylinder'),
    'tool.hexagon': () => tools.activate('hexagon'),
    'tool.parallelogram': () => tools.activate('parallelogram'),
    'tool.document': () => tools.activate('document'),
    'tool.person': () => tools.activate('person'),
    'tool.cloud': () => tools.activate('cloud'),

    'canvas.group': canvasEdit(canvasCommands.group),
    'canvas.ungroup': canvasEdit(canvasCommands.ungroup),
    'canvas.bringToFront': canvasEdit(canvasCommands.bringToFront),
    'canvas.sendToBack': canvasEdit(canvasCommands.sendToBack),
    'canvas.bringForward': canvasEdit(canvasCommands.bringForward),
    'canvas.sendBackward': canvasEdit(canvasCommands.sendBackward),
    'canvas.flipHorizontal': canvasEdit(canvasCommands.flipHorizontal),
    'canvas.flipVertical': canvasEdit(canvasCommands.flipVertical),
    // Edit the selected line's or arrow's points; not an elbow's.
    'canvas.editPoints': () => {
      const [id] = selection.ids;
      if (!canvasShown() || selection.ids.length !== 1 || id === undefined) return;
      if (pointer.editPoints(id)) syncSelection();
    },
    // In point editing, the selected points; otherwise the selection.
    'canvas.duplicate': () => {
      if (canvasShown() && pointer.duplicatePoints()) {
        commit();
        return;
      }
      canvasEdit(canvasCommands.duplicate)();
    },
    'canvas.lock': canvasEdit(canvasCommands.lock),
    'canvas.unlockAll': canvasEdit(canvasCommands.unlockAll),
    // Alt+S, or Canvas ▸ Snap to Objects: the setting, saved.
    'canvas.snapToObjects': () => void settingsState.setObjectSnap(!settingsState.objectSnap).then(reportSettingsError),
    'canvas.copyPng': () => {
      if (canvasShown()) void exporter.copyFromMenu('png');
    },
    'canvas.copySvg': () => {
      if (canvasShown()) void exporter.copyFromMenu('svg');
    },
    'canvas.exportSelection': () => {
      if (canvasShown()) exporter.open({ onlySelected: true });
    },
    'canvas.copyStyles': () => {
      if (!canvasShown()) return;
      canvasCommands.copyStyles();
      canPasteStyles = canvasCommands.canPasteStyles;
    },
    'canvas.pasteStyles': canvasEdit(canvasCommands.pasteStyles),
    'canvas.alignLeft': canvasEdit(() => canvasCommands.align('left')),
    'canvas.alignCenter': canvasEdit(() => canvasCommands.align('center')),
    'canvas.alignRight': canvasEdit(() => canvasCommands.align('right')),
    'canvas.alignTop': canvasEdit(() => canvasCommands.align('top')),
    'canvas.alignMiddle': canvasEdit(() => canvasCommands.align('middle')),
    'canvas.alignBottom': canvasEdit(() => canvasCommands.align('bottom')),
    'canvas.distributeHorizontal': canvasEdit(() => canvasCommands.distribute('horizontal')),
    'canvas.distributeVertical': canvasEdit(() => canvasCommands.distribute('vertical')),

    'help.shortcuts': () => {
      shortcutsOpen = true;
    },
    'help.openLogs': () => openLogsFolder(),
    'help.copyDiagnostics': async () => {
      await copyText(await LogService.Diagnostics(navigator.userAgent), t('error.diagnosticsCopied'));
    },
    'help.reportIssue': async () => {
      await Browser.OpenURL(issueUrl(await LogService.Build()));
    },
    'help.about': () => {
      aboutOpen = true;
    },
  };

  const dispatcher = createDispatcher(handlers, {
    // Shown, and logged locally: there is nowhere to report to, by design.
    onError: (id, error) => {
      void report(error, `command:${id}`);
      notify(t('error.command'));
    },
  });

  // The Document pane: the page's editor and its menus.
  let docPane: DocumentPane | undefined = $state();
  let canvasHost: HTMLDivElement;

  // The status bar describes the side being worked on: the one last pressed
  // or focused, when both show.
  let lastWorkedIn = $state.raw<StatusSide>('document');
  const statusSide = $derived(statusContext(view.mode, lastWorkedIn));
  // The page's words and characters, or the selection's.
  let docCounts = $state.raw({ words: 0, characters: 0 });
  // Where the open page is, for the page header: its folders, then its name.
  const pageCrumbs = $derived(
    !doc.isOpen
      ? []
      : editingTemplate
        ? // A template's place reads as Templates and its group, never the hidden folder.
          [t('templates.title'), ...(editingTemplate.group ? [editingTemplate.group] : []), editingTemplate.name]
        : openRel
          ? openRel.replace(/\.md$/i, '').split('/')
          : [pageTitle(doc.path) ?? t('file.untitled')],
  );
  const documentCounts = $derived(docCounts);
  $effect(() => {
    const note = (event: Event) => {
      const side = (event.target as Element | null)?.closest?.('[data-side]')?.getAttribute('data-side');
      if (side === 'document' || side === 'canvas') lastWorkedIn = side;
    };
    document.addEventListener('pointerdown', note, true);
    document.addEventListener('focusin', note, true);
    return () => {
      document.removeEventListener('pointerdown', note, true);
      document.removeEventListener('focusin', note, true);
    };
  });

  onMount(() => {
    // Captured: `bind:this` is nulled when the snippet's DOM is torn down,
    // which happens before this cleanup runs.
    const diagramHost = canvasHost;
    canvasHostEl = diagramHost;

    // A save reads the page's text from the editor, not on every keystroke.
    const unbindSource = doc.bindSource(() => docPane?.markdown() ?? doc.source);
    // A mono advance measured before Geist Mono resolves would be stored in
    // the user's file; the first measurement after it loads replaces it.
    invalidateAdvanceOnFontLoad();
    void LogService.Build().then((build) => (version = build.version)).catch(() => {});
    // The online services' names, for a chat error's "model · service".
    void onlineModels.loadServices().catch(() => {});
    canvas.mount(diagramHost);
    canvas.render(history.current);
    // Custom icons are drawn once the library has been read.
    void readIconLibrary();
    // Text wrapped before Geist loaded was measured with a fallback; wrap it
    // again once fonts arrive. jsdom has no FontFaceSet.
    const onFontsLoaded = () => canvas.invalidate();
    document.fonts?.addEventListener('loadingdone', onFontsLoaded);
    void highlightBlocks(history.current);

    const scenePoint = (event: PointerEvent) => {
      const rect = diagramHost.getBoundingClientRect();
      return viewport.screenToScene({
        x: event.clientX - rect.left,
        y: event.clientY - rect.top,
      });
    };

    const screenPoint = (event: { clientX: number; clientY: number }) => {
      const rect = diagramHost.getBoundingClientRect();
      return { x: event.clientX - rect.left, y: event.clientY - rect.top };
    };

    // Panning by dragging: with the middle button, or with Space held.
    let spaceHeld = false;
    let panningFrom: { x: number; y: number } | null = null;

    // Where the pointer last was during a drag, so a modifier pressed without
    // moving it can redraw the preview.
    let lastDragPoint: { x: number; y: number } | null = null;
    // The keys held at the last move, for a drag the system ends: it ends as
    // a release with them would.
    let lastMods = { alt: false, mod: false, shift: false };
    // Where the pointer last was over the canvas, for the cursor.
    let lastPointer: { x: number; y: number } | null = null;
    // The cursor for what is under the pointer and what is going on
    // (`canvas/cursor.ts`). A drag keeps the cursor it started with, except
    // a label's, which is held.
    const updateCursor = () => {
      if (pointer.dragging && !pointer.draggingLabel && !panningFrom) return;
      diagramHost.style.cursor = cursorFor({
        tool: tools.active,
        over: lastPointer && !pointer.dragging ? pointer.cursorTarget(lastPointer) : null,
        panning: panningFrom ? 'moving' : spaceHeld ? 'ready' : null,
        dragging: pointer.draggingLabel ? 'label' : null,
      });
    };
    cursorUpdate = updateCursor;
    const onDown = (event: PointerEvent) => {
      // A press inside the label editor is typing, not a canvas gesture.
      if (labelEditor?.contains(event.target)) return;
      // The right button opens the context menu; it never draws, drags or selects.
      if (event.button === 2) return;
      diagramHost.setPointerCapture(event.pointerId);
      // A press starts with no drag point: one comes with the first move.
      lastDragPoint = null;
      lastMods = { alt: event.altKey, mod: event.metaKey || event.ctrlKey, shift: event.shiftKey };
      if (event.button === 1 || spaceHeld) {
        panningFrom = screenPoint(event);
        updateCursor();
        return;
      }
      // The AI holds the page: it can be looked at and panned, not changed.
      if (history.held) return;
      // Text is placed with a click and typed; it is not a drag.
      if (tools.active === 'text') return;
      pointer.down(scenePoint(event), { additive: event.shiftKey, alt: event.altKey, mod: event.metaKey || event.ctrlKey, shift: event.shiftKey });
      // A click selects; show it now rather than on release.
      syncSelection();
      updateCursor();
    };
    // Drawn at most once per frame: a pointer reports moves faster than the
    // screen redraws. Every move still reaches the pointer handler, so a pen
    // stroke or an eraser trail keeps every point.
    const drawDrag = frameThrottle((point: { x: number; y: number }, shift: boolean, alt: boolean, mod: boolean) => {
      if (!pointer.dragging) return;
      if (tools.active === 'eraser') {
        canvas.setErasing(pointer.erasing, pointer.eraserTrail);
        return;
      }
      // Live feedback: the drag's result drawn as it would be committed, or the
      // scene as it is when the drag would change nothing.
      const preview = pointer.preview(point, { shift, alt, mod });
      canvas.render(preview ?? history.current);
      // Where a moving selection is, once it has moved.
      const moving = new Set(pointer.moving);
      const carried = preview && moving.size > 0 ? preview.elements.filter((e) => moving.has(e.id)) : [];
      if (carried.length > 0) canvas.setReadout(boundsOf(carried), drawnBoundsOf(carried));
      else canvas.setReadout(null);
      canvas.setMarquee(pointer.marquee);
      canvas.setSnapGuides(pointer.snapGuides);
      // The shapes this arrow would attach to, shown while it is drawn.
      canvas.setBindingCandidates(pointer.bindingCandidates, pointer.snapSpots);
    });
    const drawPan = frameThrottle(() => applyView());
    // What the pointer is over, looked up once a frame: a disc under the
    // handle it is on (none while dragging), and the cursor.
    const drawHover = frameThrottle((point: { x: number; y: number }, alt: boolean, shift: boolean) => {
      canvas.setHoverHandle(pointer.hoveredHandle(point));
      // In point editing, Alt shows the point an Alt-click would add.
      if (pointer.editingPoints && !pointer.dragging) canvas.render((alt ? pointer.appendPreview(point, { shift }) : null) ?? history.current);
      updateCursor();
      // With the Arrow tool, the shape a press would start on.
      if (!pointer.dragging && !pointer.drawingPoints) canvas.setBindingCandidates(pointer.bindingCandidates);
      // With a tool that places a box, where its start would snap.
      if (!pointer.dragging) canvas.setSnapGuides(pointer.snapGuides);
    });
    const drawClicking = frameThrottle((point: { x: number; y: number }, shift: boolean) => {
      canvas.render(pointer.pointsPreview(point, { shift }) ?? history.current);
    });
    const onMove = (event: PointerEvent) => {
      if (panningFrom) {
        const now = screenPoint(event);
        viewport.panBy(now.x - panningFrom.x, now.y - panningFrom.y);
        panningFrom = now;
        drawPan();
        return;
      }
      const point = scenePoint(event);
      lastDragPoint = point;
      lastPointer = point;
      pointerOnCanvas = point;
      // Back on the canvas, the pointer is where a paste lands, not the right-click.
      contextSpot = null;
      lastMods = { alt: event.altKey, mod: event.metaKey || event.ctrlKey, shift: event.shiftKey };
      pointer.move(point, { alt: event.altKey, mod: event.metaKey || event.ctrlKey, shift: event.shiftKey });
      drawHover(point, event.altKey, event.shiftKey);
      // Drawing click by click: the next segment follows the pointer, pressed
      // or not; a press there draws nothing of its own.
      if (pointer.drawingPoints) {
        drawClicking(point, event.shiftKey);
        canvas.setBindingCandidates(pointer.bindingCandidates, pointer.snapSpots);
        return;
      }
      if (!pointer.dragging) return;
      drawDrag(point, event.shiftKey, event.altKey, event.metaKey || event.ctrlKey);
    };
    const onUp = (event: PointerEvent) => {
      if (labelEditor?.contains(event.target)) return;
      // The right button belongs to the context menu, on release as on press.
      if (event.button === 2) return;
      finish(scenePoint(event), { alt: event.altKey, mod: event.metaKey || event.ctrlKey, shift: event.shiftKey }, true);
    };
    // A drag the system ends without a release (a touch cancelled, the
    // pointer taken away, the window losing focus to an alert or a gesture)
    // ends as a release does, where the drag last was; nothing is left
    // following the pointer. After a release there is no drag, so the lost
    // capture every release brings does nothing.
    const onCutOff = () => {
      if (!pointer.dragging && !panningFrom) return;
      // Before it moved, a press cut off is no click: it ends as nothing.
      if (!lastDragPoint && !panningFrom) {
        pointer.cancel();
        finish(null, lastMods, false);
        return;
      }
      // A pan needs no point: it keeps where it got to.
      finish(lastDragPoint ?? { x: 0, y: 0 }, lastMods, false);
    };
    /**
     * The end of a press at `point`: `released` by the user, else cut off by
     * the system; no point when it was cancelled before it moved.
     */
    const finish = (point: { x: number; y: number } | null, mods: { alt: boolean; mod: boolean; shift: boolean }, released: boolean) => {
      lastDragPoint = null;
      // Nothing from before the release may be drawn after it.
      drawDrag.cancel();
      drawClicking.cancel();
      if (panningFrom) {
        panningFrom = null;
        drawPan.cancel();
        applyView();
        updateCursor();
        return;
      }
      if (tools.active === 'text' || !point) {
        canvas.setSnapGuides([]);
        canvas.setMarquee(null);
        if (!released || !point) return;
        // Placed where the click snaps, as a drawn box starts.
        const at = pointer.snapPlacement(point, { mod: mods.mod });
        tools.escape();
        // After the release, so the click's own focus change cannot close it.
        queueMicrotask(() => placeText(at));
        return;
      }
      const placed = pointer.up(point, mods);
      if (placed) {
        tools.escape();
        const element = history.current.elements.find((e) => e.id === placed);
        // After the release, so the click's own focus change cannot close it.
        if (element?.type === 'code') queueMicrotask(() => editCode(element));
        else if (element) queueMicrotask(() => editElement(element));
      }
      canvas.setMarquee(null);
      canvas.setSnapGuides([]);
      canvas.setReadout(null);
      canvas.setErasing(new Set(), []);
      canvas.setBindingCandidates([]);
      commit();
      // The last frame drawn was a preview, possibly of a place the release
      // did not commit (a drag back to its start changes nothing, so nothing
      // republishes). Show what is. Unchanged elements are skipped. While a
      // line is drawn click by click, what is includes its next segment.
      canvas.render(pointer.pointsPreview(point, { shift: mods.shift }) ?? history.current);
      updateCursor();
    };
    // Right-click: an unselected element under the pointer becomes the
    // selection first, then the menu opens at the pointer for it.
    const onContextMenu = (event: MouseEvent) => {
      event.preventDefault();
      if (!canvasShown() || labelEditor?.contains(event.target)) return;
      const hit = rightClickHit(history.current, scenePoint(event as PointerEvent));
      const next = contextSelection(history.current, selection.ids, hit);
      if (next.join(' ') !== selection.ids.join(' ')) {
        selection.clear();
        next.forEach((id, i) => selection.click(id, { additive: i > 0 }));
        syncSelection();
      }
      openContextMenu({ x: event.clientX, y: event.clientY });
    };
    const onDoubleClick = (event: MouseEvent) => {
      if (labelEditor?.contains(event.target)) return;
      // A double-click on a fixed segment of the selected elbow lets it go,
      // before it could open the label editor. On a bend it removes nothing.
      if (pointer.releaseSegmentAt(scenePoint(event as PointerEvent))) {
        commit();
        return;
      }
      // A line's points are edited by double-click, an arrow's with Cmd/Ctrl
      // (a plain double-click types its label).
      if (pointer.doubleClick(scenePoint(event as PointerEvent), { mod: event.metaKey || event.ctrlKey })) {
        syncSelection();
        return;
      }
      const element = editableAt(history.current, scenePoint(event as PointerEvent), hitTolerance());
      if (element?.type === 'code') editCode(element);
      else if (element) editElement(element);
    };
    const onWheel = (event: WheelEvent) => {
      if (labelEditor?.contains(event.target)) return;
      event.preventDefault();
      const action = wheelAction(event);
      if (action.kind === 'zoom') {
        zoomTo(viewport.zoom * action.factor, screenPoint(event));
      } else {
        viewport.panBy(action.dx, action.dy);
        applyView();
      }
    };
    // Shift constrains a drag and Alt copies it, and the preview follows either
    // key even when the pointer does not move: the drag is redrawn where the
    // pointer last was, so the release commits what is on screen.
    const onModifier = (event: KeyboardEvent) => {
      if (!['Shift', 'Alt', 'Meta', 'Control'].includes(event.key)) return;
      // In point editing, Alt shows or hides the next point where the pointer is.
      if (!pointer.dragging && pointer.editingPoints && lastPointer) {
        drawHover(lastPointer, event.altKey, event.shiftKey);
        return;
      }
      if (!pointer.dragging || !lastDragPoint) return;
      lastMods = { alt: event.altKey, mod: event.metaKey || event.ctrlKey, shift: event.shiftKey };
      // Through the frame throttle, so a move queued before the key cannot
      // draw over this with the old state.
      drawDrag(lastDragPoint, event.shiftKey, event.altKey, event.metaKey || event.ctrlKey);
    };
    const onSpace = (event: KeyboardEvent) => {
      if (event.key !== ' ') return;
      // Always cleared on release, wherever focus went while it was held.
      if (event.type === 'keyup') {
        spaceHeld = false;
        updateCursor();
        return;
      }
      const menuOpen = contextMenu !== null || filesMenuAt !== null || treeMenuAt !== null;
      if (canvasKeyStandsDown(event.target as Element | null, event.key, event.defaultPrevented, menuOpen)) return;
      if (editTarget(event.target as Element | null, { canvasVisible: canvasShown() }) !== 'canvas') return;
      spaceHeld = true;
      updateCursor();
      event.preventDefault();
    };
    const releaseSpace = () => (spaceHeld = false);
    diagramHost.addEventListener('pointerdown', onDown);
    diagramHost.addEventListener('pointermove', onMove);
    // Leaving the canvas, nothing on it is hovered any more: without this the
    // disc drawn by the last move inside (on a handle) stays until the next.
    const onLeave = () => {
      pointerOnCanvas = null;
      drawHover.cancel();
      canvas.setHoverHandle(null);
    };
    diagramHost.addEventListener('pointerleave', onLeave);
    // A picture dragged from Media lands where it is dropped, its attachment reused.
    const isAttachment = (event: DragEvent) => Boolean(event.dataTransfer?.types.includes(ATTACHMENT_DRAG));
    const onDragOver = (event: DragEvent) => {
      if (isAttachment(event)) event.preventDefault();
    };
    const onDrop = (event: DragEvent) => {
      if (!isAttachment(event)) return;
      event.preventDefault();
      const name = event.dataTransfer!.getData(ATTACHMENT_DRAG);
      if (isPictureName(name)) void placePictures([name], canvasAt(event.clientX, event.clientY) ?? viewMiddle());
      else notify(t('canvas.onlyPictures'));
    };
    diagramHost.addEventListener('dragover', onDragOver);
    diagramHost.addEventListener('drop', onDrop);
    diagramHost.addEventListener('pointerup', onUp);
    diagramHost.addEventListener('pointercancel', onCutOff);
    diagramHost.addEventListener('lostpointercapture', onCutOff);
    window.addEventListener('blur', onCutOff);
    diagramHost.addEventListener('wheel', onWheel, { passive: false });
    diagramHost.addEventListener('dblclick', onDoubleClick);
    diagramHost.addEventListener('contextmenu', onContextMenu);
    labelEditor = new LabelEditor(diagramHost);
    codeEditor = new CodeEditor(diagramHost);
    window.addEventListener('keydown', onSpace);
    window.addEventListener('keyup', onSpace);
    window.addEventListener('keydown', onModifier);
    window.addEventListener('keyup', onModifier);
    window.addEventListener('blur', releaseSpace);
    // The webview's own menu (Reload and all) only where there is text to
    // cut, copy or paste; the canvas opens bava's menu itself.
    const onAnyContextMenu = (event: MouseEvent) => {
      if (!keepsBrowserMenu(event.target as Element | null)) event.preventDefault();
    };
    window.addEventListener('contextmenu', onAnyContextMenu);
    // Files may have changed outside bava (Finder, sync): re-read the tree,
    // and which links reach a page.
    const onWindowFocus = () => {
      void space.refresh();
      void docPane?.refreshLinks();
    };
    window.addEventListener('focus', onWindowFocus);

    // The stage is sized at mount; follow the pane as the window or the
    // splitters change it.
    const sizeObserver =
      typeof ResizeObserver === 'undefined'
        ? null
        : new ResizeObserver(() => {
            canvas.resize(diagramHost.clientWidth, diagramHost.clientHeight);
            measureToolbar(diagramHost.clientWidth);
          });
    sizeObserver?.observe(diagramHost);

    // Tool shortcuts are global while the canvas has focus. Ignored while a
    // text field has it, or typing D2 would switch tools on every keystroke.
    const onKeyDown = (event: KeyboardEvent) => {
      // Canvas keys stand down while typing, inside a dialog, or with the
      // canvas hidden. Backspace must not empty a canvas nobody can see.
      // A focused control keeps its own Enter, Space, Tab and arrows.
      const menuOpen = contextMenu !== null || filesMenuAt !== null || treeMenuAt !== null;
      if (canvasKeyStandsDown(event.target as Element | null, event.key, event.defaultPrevented, menuOpen)) return;
      const typing =
        editTarget(event.target as Element | null, { canvasVisible: canvasShown() }) !== 'canvas';

      const handled = handleKey(event, {
        deleteSelection: () => {
          // In point editing, Delete removes the selected points; with none
          // selected, the line itself.
          if (pointer.deletePoints()) {
            commit();
            return;
          }
          canvasEdit(canvasCommands.deleteSelection)();
        },
        nudge: (dx, dy) => {
          // A frame carries its contents and a group its children, by keyboard
          // exactly as by mouse.
          // An attached arrow whose shape is not selected stays put.
          const ids = new Set(carriedWith(history.current, nudged(history.current, selection.ids)).map((element) => element.id));
          if (ids.size === 0) return;
          history.mutate((draft) => {
            for (const element of draft.elements) {
              if (!ids.has(element.id)) continue;
              element.x += dx;
              element.y += dy;
            }
          });
          commit();
        },
        escape: () => {
          // Escape finishes a line drawn click by click, or leaves point
          // editing, before anything else.
          if (pointer.escape()) {
            canvas.setBindingCandidates([]);
            commit();
            canvas.render(history.current);
            return;
          }
          tools.escape();
          selection.clear();
          syncSelection();
          published = history.current;
        },
        activateTool: (tool) => tools.activate(tool),
        toggleLock: () => tools.toggleLock(),
        editSelection: () => {
          // Enter finishes a line drawn click by click, or edits a selected
          // line's points; anything else, its text.
          if (pointer.enter()) {
            canvas.setBindingCandidates([]);
            commit();
            canvas.render(history.current);
            return;
          }
          editSelection();
        },
      }, { typing });

      if (handled) event.preventDefault();
    };
    window.addEventListener('keydown', onKeyDown);

    // Shortcuts on punctuation keys cannot be native accelerators (Wails on
    // Windows never matches them), so the page handles them, in the capture
    // phase so no editor or field answers first.
    const onShortcut = (event: KeyboardEvent) => {
      const id = shortcutFor(event);
      if (!id) return;
      // A canvas-scoped key belongs to whatever has focus when that is not
      // the canvas: ⌘] indents in the editor, ⇧H types a capital H.
      if (canvasOnly.has(id) && editTarget(event.target as Element | null, { canvasVisible: canvasShown() }) !== 'canvas') {
        return;
      }
      event.preventDefault();
      event.stopPropagation();
      void dispatcher.dispatch({ id });
    };
    window.addEventListener('keydown', onShortcut, true);

    const onBlur = () => void autosave.focusLost();
    window.addEventListener('blur', onBlur);

    const offMenu = Events.On(MENU_COMMAND_EVENT, (event) => {
      void dispatcher.dispatch(event.data as Command);
    });

    void settingsLoad.catch((error: unknown) => {
      void report(error, 'settings');
      notify(t('error.settingsLoad'));
    });

    // Anything nothing else caught: logged, and shown per the error policy.
    const removeErrorHandlers = installErrorHandlers(window, {
      report,
      onUnexpected: (error) => errors.unexpected(error),
    });
    // Go recovered from a panic.
    const offQuit = Events.On('app:quit', () => void quitWhenSettled());
    const offAppError = Events.On('app:error', (event) => errors.unexpected(event.data as GoError));
    // Files dragged from the desktop onto the Document, added where they land.
    // How far an import has got, while its dialog shows it.
    const offProgress = Events.On('progress', (event) => {
      const step = event.data as { task: string; done: number; total: number };
      if (step.task === 'import' && importing?.progress) importing = { ...importing, progress: { done: step.done, total: step.total } };
      if (step.task === 'zip' && zipExport?.writing) zipExport = { ...zipExport, writing: { done: step.done, total: step.total } };
    });
    // The Space's page order could not be read, so it starts afresh; the old file is kept.
    const offSetAside = Events.On('space:fileSetAside', (event) => {
      const kept = event.data as { root: string; name: string };
      if (kept.root === space.root) notify(t('space.fileSetAside').replace('{name}', kept.name));
    });
    const offDrop = Events.On('files:dropped', (event) => {
      const drop = event.data as { paths: string[]; x: number; y: number };
      const files = drop.paths.map((path) => ({ path }));
      // On the canvas, pictures go on the canvas where they land; elsewhere, to the page.
      const onCanvas = canvasAt(drop.x, drop.y);
      if (onCanvas) void addPicturesToCanvas(files, onCanvas);
      else void addMediaFiles(files, { x: drop.x, y: drop.y });
    });
    // Told once: the previous session ended unexpectedly, or the webview was
    // reloaded after its process died.
    void LogService.TakeNotices()
      .then((notices) => (notices ?? []).forEach((notice) => errors.notice(notice as GoNotice)))
      .catch((error: unknown) => void report(error, 'notices'));

    // The user's own agent: whether it is connected, and each tool it runs.
    const offAgentStatus = Events.On('agent:status', (event) => agentView.status(event.data as AgentStatus));
    const offAgentStep = Events.On('agent:step', (event) => {
      const step = event.data as Step;
      agentView.step(step);
      if (step.tool === 'create_page' && step.state === 'done') roundSummary.created(step.subject);
    });
    // A chat's reply: its words, steps, notes and end.
    const offChat = Events.On('chat:event', (event) => {
      const e = event.data as ChatEvent;
      chatPane.event(e);
      if (e.kind === 'done' && space.root) void space.refresh();
    });
    // A page the agent created arrives claimed: the tree is read again to show it.
    const offAgentClaims = Events.On('agent:claims', (event) => {
      const held = (event.data as Claim[] | null) ?? [];
      claims.set(held);
      for (const [page, holder] of replyEdits) if (!held.some((c) => c.page === page && c.holder === holder)) replyEdits.delete(page);
      roundSummary.claims(claims.heldBy('agent'));
      if (space.root) void space.refresh();
    });
    // The user's own agent asks what only the window knows.
    const offAgentAsks = listenForAsks(
      pageAnswers({
        root: () => space.root,
        open: openAsOnScreen,
        openDoc: () => (openRel && doc.isOpen ? (docPane?.currentDoc() ?? null) : null),
        elements: () => history.current.elements,
        selectedIds: () => selectedIds,
        selectedText: () => docPane?.selectedText() ?? '',
        icons: async () => [
          ...(await Promise.all((['line', 'solid', 'logo'] as const).map((set) => loadSet(set)))).flat(),
          ...(loadedSet('custom') ?? []),
        ],
        readClosed: (work) => pageWork.read(work),
        holds: (path) => claims.holds(path),
        organise: async (args) => {
          // In turn with every rename, move and Trash, the lock check included.
          const answer = await queued(() => organise(args, {
            index: () => space.index(true),
            relocate: async (op) => {
              const moved = await relocateNow(op);
              if (!moved.error) aiMoves.push({ from: op.path, to: moved.path, kind: op.kind });
              return moved;
            },
            trash: (path) => trashPath(path),
            createFolder: async (folder, name) => {
              const made = await space.apply({ kind: 'createFolder', folder, name });
              return { path: made.path, error: made.error ?? '' };
            },
          }));
          const holder = args.holder ?? 'agent';
          if (holder === 'agent') roundSummary.organised(args, answer);
          else if (holder.startsWith('chat:')) chatPane.forChat(holder.slice('chat:'.length))?.organised(args, answer);
          return answer;
        },
        // Claiming the open page: the user's words saved first, then read-only.
        // The AI's changes: the open page in its editor and scene, then saved;
        // a page not on screen in the worker, its state from before kept.
        applyOpen: async (path, change, holder) => {
          const view = docPane?.editorView();
          if (!view) throw new AnswerError(`${path} is not shown yet; try again.`);
          // It could never be saved: refused as Go refuses it for a closed page.
          if (doc.canvasError) throw new AnswerError(`The canvas of ${path} cannot be read.`);
          const screened = await screenAgentChange(path, change);
          const drawn = expandDiagrams(screened.edit, history.current.elements, { fit: fitArriving, resolveIcon: resolveD2Icon, measureText: fitter.measureText });
          const join = holder.startsWith('chat:') && replyEdits.get(path) === holder;
          const answer = applyToOpen(path, { view, history, pageLocked: docPane?.pageLocked() ?? false }, drawn, fitter, join);
          if (holder.startsWith('chat:') && answer.report.applied.length > 0) replyEdits.set(path, holder);
          answer.report.refused.unshift(...screened.refused);
          answer.report.applied.push(...screened.notes);
          if (!answer.stale && !answer.locked) recordChange(holder, path, answer.report);
          commit();
          if (answer.report.applied.length > 0) await save();
          return answer;
        },
        applyClosed: async (path, file, change, holder) => {
          const theme = Object.fromEntries(SIZING_VARIABLES.map((name) => [name, readRootVariable(name)]));
          const existing = ((file.scene as { elements?: SceneElement[] }).elements ?? []) as SceneElement[];
          const screened = await screenAgentChange(path, change);
          const drawn = expandDiagrams(screened.edit, existing, { fit: fitArriving, resolveIcon: resolveD2Icon, measureText: fitter.measureText });
          const answer = await pageWork.apply({ kind: 'apply', path, file, edit: drawn, theme, fonts: pageFonts() });
          answer.report.refused.unshift(...screened.refused);
          answer.report.applied.push(...screened.notes);
          if (answer.file && space.root) before.remember(space.root, path, file, answer.file);
          if (answer.file) recordChange(holder, path, answer.report);
          return answer;
        },
        typingPause: () => waitForPause(() => lastEditAt, TYPING_PAUSE),
        claimOpen: async (path) => {
          if (docPane?.pageLocked()) return true;
          claims.holdNow(path);
          if (doc.dirty) await save();
          return false;
        },
      }),
    );

    return () => {
      offAgentAsks();
      offAgentStatus();
      offAgentStep();
      offAgentClaims();
      offChat();
      removeErrorHandlers();
      offAppError();
      offQuit();
      offProgress();
      offSetAside();
      offDrop();
      offMenu();
      window.removeEventListener('keydown', onShortcut, true);
      clearTimeout(noticeTimer);
      window.removeEventListener('blur', onBlur);
      autosave.destroy();
      diagramHost.removeEventListener('pointerdown', onDown);
      diagramHost.removeEventListener('pointermove', onMove);
      diagramHost.removeEventListener('pointerleave', onLeave);
      diagramHost.removeEventListener('dragover', onDragOver);
      diagramHost.removeEventListener('drop', onDrop);
      diagramHost.removeEventListener('pointerup', onUp);
      diagramHost.removeEventListener('pointercancel', onCutOff);
      diagramHost.removeEventListener('lostpointercapture', onCutOff);
      window.removeEventListener('blur', onCutOff);
      diagramHost.removeEventListener('wheel', onWheel);
      diagramHost.removeEventListener('dblclick', onDoubleClick);
      diagramHost.removeEventListener('contextmenu', onContextMenu);
      document.fonts?.removeEventListener('loadingdone', onFontsLoaded);
      drawDrag.cancel();
      drawPan.cancel();
      drawClicking.cancel();
      labelEditor?.destroy();
      codeEditor?.destroy();
      codeEditor = null;
      labelEditor = null;
      window.removeEventListener('contextmenu', onAnyContextMenu);
      window.removeEventListener('focus', onWindowFocus);
      window.removeEventListener('keydown', onSpace);
      window.removeEventListener('keyup', onSpace);
      window.removeEventListener('keydown', onModifier);
      window.removeEventListener('keyup', onModifier);
      window.removeEventListener('blur', releaseSpace);
      sizeObserver?.disconnect();
      window.removeEventListener('keydown', onKeyDown);
      unbindSource();
      canvas.destroy();
      theme.destroy();
    };
  });

  // Effects belong at initialisation, not inside onMount: an effect created in
  // a mount callback is orphaned and Svelte throws.
  //
  // Each page that arrives is handed to the Document editor once: opening,
  // reloading, a new page, closing. Never while it is being typed in. A pane
  // mounted again (after a failure) is handed the page too; until then saving
  // reads the file's text, never an empty editor.
  $effect(() => {
    const pane = docPane;
    void doc.generation;
    untrack(() => {
      // A page the AI changed while it was not on screen opens with its undo
      // history starting from before the AI's first change.
      const prior = openRel && space.root ? before.take(space.root, openRel, doc.source) : null;
      pane?.setPage(doc.source, doc.path, prior?.source ?? null);
      if (prior) startCanvasFrom((prior.scene as { elements?: unknown[] }).elements ?? []);
    });
  });

  // The native menu shows checks and enabled items from this state. Go never
  // guesses at it; the frontend reports every change.
  // What the menu enables items from (`when` in its spec); the command
  // palette leaves out what it says cannot run.
  const menuState = $derived({
    hasSelection,
    canPasteStyles,
    hasLocked: published.elements.some(isLocked),
    hasDocument: doc.path !== null || published.elements.length > 0,
    showsCanvas: view.showsCanvas,
    hasSpace: space.root !== null,
  });
  // The palette's rows, from the same state.
  const paletteList = $derived(
    paletteOpen ? paletteGroups(paletteCommands(menuSpec as MenuSpec, platform, menuState), paletteQuery, recentIds, t('palette.recent')) : [],
  );
  const paletteRows = $derived(paletteList.reduce((sum, group) => sum + group.commands.length, 0));
  // Within the rows, however the list changed while it was open.
  const paletteRow = $derived(Math.max(0, Math.min(paletteHighlighted, paletteRows - 1)));

  $effect(() => {
    const state = {
      ...menuState,
      viewMode: view.mode,
      showsFiles: view.showsFiles,
      showsAI: view.showsAI,
      theme: theme.choice,
      tool: tools.active,
      objectSnap: settingsState.objectSnap,
      recents: recents.paths,
    };
    void MenuService.SetState(state).catch(() => {
      // Outside the app shell (a test, a plain browser) there is no menu.
    });
  });

  // Shape colours are theme tokens read into Konva, which cannot see CSS: a
  // theme change re-reads them. The theme writes its attribute synchronously,
  // so the new values are in place when this runs.
  $effect(() => {
    void theme.resolved;
    canvas.restyle();
    untrack(canvasChanged);
  });

  // Repaint when a new snapshot is published.
  $effect(() => {
    canvas.render(published);
    void highlightBlocks(published);
    untrack(() => loadPictures(published));
    untrack(() => loadIcons(published));
  });
</script>

{#snippet filesSection()}
    <div class="files-header">
      <button type="button" class="files-fold" data-section="files" aria-expanded={!view.filesFolded} onclick={() => foldSection('files')}>
        <span class="files-chevron" class:folded={view.filesFolded}><ToolIcon id="chevronDown" size="sm" /></span>
        <span class="files-title">{t('pane.files')}</span>
      </button>
      <button
        type="button"
        class="bava-icon-button files-button"
        aria-label={t('tags.filter')}
        title={t('tags.filter')}
        aria-haspopup="dialog"
        aria-pressed={chosenTags.length > 0}
        onclick={(event) => openTagFilter(event.currentTarget)}
      >
        <ToolIcon id="tag" size="sm" />
      </button>
      <button
        type="button"
        class="bava-icon-button files-button"
        aria-label={t('tree.add')}
        title={t('tree.add')}
        aria-haspopup="menu"
        onclick={(event) => {
          const box = event.currentTarget.getBoundingClientRect();
          filesMenuAt = { x: box.left, y: box.bottom };
        }}
      >
        <ToolIcon id="more" size="sm" />
      </button>
    </div>
    {#if !view.filesFolded}
      {#if chosenTags.length > 0}
        <div class="tag-chips">
          {#each chosenTags as tag (tag)}
            <TagChip {tag} removeLabel={t('tags.removeFilter').replace('{tag}', tag)} onRemove={() => toggleTag(tag)} />
          {/each}
          <button type="button" class="tag-clear" onclick={() => (chosenTags = [])}>{t('tags.clear')}</button>
          <span class="tag-count">{t('tags.filtered').replace('{count}', String(filteredTree?.filter((row) => row.entry.kind === 'page').length ?? 0)).replace('{total}', String(tagPages.length))}</span>
        </div>
      {/if}
      <div class="side-scroll">
      <SpaceTree
        folders={filteredTree ? foldersOf(filteredTree) : space.folders}
        rows={filteredTree ?? space.rows}
        expanded={filteredTree ? filteredTree.filter((row) => row.entry.kind === 'folder').map((row) => row.entry.path) : space.expanded}
        pending={space.pending}
        activePath={openRel}
        reveal={revealing}
        unsavedPath={doc.dirty ? openRel : null}
        claimedPaths={claims.pages}
        {renameRequest}
        menuPath={treeMenuAt?.path ?? null}
        onRenameStarted={() => (renameRequest = null)}
        onToggle={(folder) => {
          if (!filteredTree) void space.toggle(folder);
        }}
        onOpen={(path) => void showPage(path)}
        onRename={(path, name) => void userRelocate({ kind: 'rename', path, name })}
        onCommitNew={(name) => void commitNew(name)}
        onCancelNew={() => space.cancelNew()}
        onMove={(path, folder, index) => {
          // Nothing moves while the tree shows only some pages.
          if (!filteredTree) void userRelocate({ kind: 'move', path, folder, index });
        }}
        onTrash={(path) => void userTrash(path)}
        onContextMenu={(path, anchor) => (treeMenuAt = { path, anchor })}
      />
      </div>
    {/if}
{/snippet}

{#snippet mediaSection()}
  <div class="files-header">
    <button type="button" class="files-fold" data-section="media" aria-expanded={!view.mediaFolded} onclick={() => foldSection('media')}>
      <span class="files-chevron" class:folded={view.mediaFolded}><ToolIcon id="chevronDown" size="sm" /></span>
      <span class="files-title">{t('pane.media')}</span>
    </button>
  </div>
  {#if !view.mediaFolded}
    <MediaSection
      items={mediaList}
      thumb={mediaThumb}
      onAdd={() => void addToMedia()}
      onOpenDialog={() => {
        mediaDialogOpen = true;
        void refreshMedia();
      }}
      onPlace={(name) => {
        // Only into a page shown in the Document.
        if (!doc.isOpen || openRel === null || !view.showsDocument) return;
        docPane?.insertMedia([name]);
        void refreshMedia();
      }}
    />
  {/if}
{/snippet}

{#snippet filesSettings()}
  <FilesSection
    mode={settingsState.autosave}
    delayMs={settingsState.autosaveDelayMs}
    onModeChange={(mode) => void settingsState.setAutosave(mode).then(reportSettingsError)}
    onDelayChange={(ms) => void settingsState.setAutosaveDelay(ms).then(reportSettingsError)}
  />
{/snippet}

{#snippet canvasSettings()}
  <CanvasSection
    arrowBinding={settingsState.arrowBinding}
    midpointSnap={settingsState.midpointSnap}
    objectSnap={settingsState.objectSnap}
    onArrowBindingChange={(on) => void settingsState.setArrowBinding(on).then(reportSettingsError)}
    onMidpointSnapChange={(on) => void settingsState.setMidpointSnap(on).then(reportSettingsError)}
    onObjectSnapChange={(on) => void settingsState.setObjectSnap(on).then(reportSettingsError)}
  />
{/snippet}

{#snippet aiSettings()}
  <AISection
    allowEdits={settingsState.allowAIEdits}
    allowAgents={settingsState.allowAgents}
    port={settingsState.agentPort}
    idleMinutes={settingsState.agentIdleMinutes}
    waitSeconds={settingsState.modelWaitSeconds}
    status={agentView.current}
    onAllowEditsChange={(on) => void settingsState.setAllowAIEdits(on).then(reportSettingsError).then(configureAgent)}
    onAllowAgentsChange={(on) => void settingsState.setAllowAgents(on).then(reportSettingsError).then(configureAgent)}
    onPortChange={(port) => void settingsState.setAgentPort(port).then(reportSettingsError).then(configureAgent)}
    onIdleChange={(minutes) => void settingsState.setAgentIdleMinutes(minutes).then(reportSettingsError).then(configureAgent)}
    onWaitChange={(seconds) => void settingsState.setModelWaitSeconds(seconds).then(reportSettingsError)}
    onNewCode={() => void AgentService.NewCode().then((status) => agentView.status(status as AgentStatus))}
    onCopy={(text) => void copyText(text, t('settings.ai.copied'))}
    local={settingsState.local}
    localState={localModel.state}
    models={localModel.models}
    localProblem={localModel.problem}
    roomFrom={localModel.roomFrom}
    onPickApp={(app) => void localModel.pickApp(app)}
    onAddress={(address) => void localModel.setAddress(address)}
    onConnect={() => void localModel.connect()}
    onChooseModel={(model) => void localModel.choose(model)}
    onRoom={(room) => void localModel.setRoom(room)}
    onlineModels={settingsState.online as OnlineModel[]}
    online={onlineModels}
    onWithdraw={() => void withdrawConsent()}
  />
{/snippet}

{#snippet agentPane()}
  <AgentPane
    bare
    status={agentView.current}
    lines={agentView.lines}
    claimed={claims.pages}
    summary={roundSummary.shown}
    onStop={(page) => stopClaim(page)}
    onOpenSettings={() => {
      settingsSection = 'ai';
      settingsOpen = true;
    }}
    onClear={() => {
      agentView.clear();
      roundSummary.clear();
    }}
    onClose={() => view.toggleAI()}
  />
{/snippet}

{#snippet aiPaneView()}
  <AIPane
    bind:this={aiPaneShown}
    pane={chatPane}
    mode={aiMode}
    model={modelLabel(models)}
    {attachItems}
    modelItems={modelMenu(models)}
    onModel={(id) => {
      if (id === 'settings') {
        settingsSection = 'ai';
        settingsOpen = true;
      } else if (id.startsWith('model:')) void settingsState.saveAI({ activeModel: id.slice('model:'.length) }).then(reportSettingsError);
    }}
    agent={agentPane}
    onAttach={attachChosen}
    onOpenSettings={() => {
      settingsSection = 'ai';
      settingsOpen = true;
    }}
    onOpenLink={(url) => void Browser.OpenURL(url)}
    onClose={() => view.toggleAI()}
    onDelete={(id) => void deleteChat(id)}
    answeredBy={errorAnsweredBy}
    onCopy={(text) => void copyText(text, t('chat.error.copied'))}
  />
{/snippet}

{#snippet advancedSettings()}
  <AdvancedSection
    verbose={settingsState.verboseLogging}
    onVerboseChange={(on) => void settingsState.setVerboseLogging(on).then(reportSettingsError)}
  />
{/snippet}

<!-- Inert while the splash covers it: no focus or reading behind the cover. -->
<div class="app" inert={!launch.ready}>
<Shell
  open={doc.isOpen || space.root !== null}
  pageOpen={doc.isOpen}
  {...statusLocation({ spaceRoot: space.root, spaceName: space.name, pagePath: openRel, filePath: doc.path ?? null })}
  hints={noFileHints}
  title={pageTitle(doc.path) ?? t('file.untitled')}
  dirty={doc.dirty}
  words={doc.isOpen && statusSide === 'document' ? documentCounts.words : undefined}
  characters={doc.isOpen && statusSide === 'document' ? documentCounts.characters : undefined}
  status={notice ??
    (doc.canvasError
      ? t('status.canvasUnreadable')
      : autosave.pauseReason === 'conflict'
        ? t('status.autosavePaused')
        : autosave.pauseReason === 'error'
          ? t('status.autosaveFailed')
          : undefined)}
  themeChoice={theme.choice}
  onChooseTheme={(choice) => theme.set(choice)}
  pageWidth={settingsState.pageWidth}
  onPageWidth={(width) => void settingsState.setPageWidth(width)}
  {view}
  bind:settingsOpen
  {settingsSection}
  ai={aiPaneView}
  settings={[
    { value: 'files', label: t('settings.files'), icon: 'folder', content: filesSettings },
    { value: 'canvas', label: t('settings.canvas'), icon: 'grid', content: canvasSettings },
    { value: 'ai', label: t('settings.ai'), icon: 'ai', content: aiSettings },
    { value: 'advanced', label: t('settings.advanced'), icon: 'code', content: advancedSettings },
  ]}
  onPanelError={(panel, error) => void report(error, `panel:${panel}`)}
>


  {#snippet start()}
    <StartScreen
      recents={spaceChoices(recents.entries, cannotOpen).map((choice) => ({
        path: choice.path,
        name: choice.name,
        when: choice.openedAt ? new Date(choice.openedAt).toLocaleDateString(undefined, { day: 'numeric', month: 'short' }) : '',
        missing: choice.missing,
      }))}
      onNewSpace={openNewSpace}
      onOpenSpace={() => void chooseSpace()}
      onOpenFile={() => void openFile()}
      onOpenRecent={(path) => (cannotOpen.includes(path) ? void findAgain(path) : void openPath(path))}
      onRemoveRecent={(path) => void removeSpace(path)}
    />
  {/snippet}

  {#snippet files()}
    {#if space.root}
      <SpaceSwitcher
        name={space.name}
        root={space.root}
        recents={spaceChoices(recents.entries, cannotOpen).map(({ path, name, missing }) => ({ path, name, missing }))}
        onSelect={(id) => {
          if (id.startsWith('recent:')) openRecentSpace(id.slice('recent:'.length));
          else if (id === 'space.new') openNewSpace();
          else if (id === 'space.open') void chooseSpace();
          else if (id === 'file.open') void openFile();
          else if (id === 'space.trash') void openTrash();
          else if (id === 'space.templates') openTemplates();
          else if (id === 'space.settings') spaceSettingsOpen = true;
          else if (id === 'space.remove' && space.root) void removeSpace(space.root);
          else if (id === 'space.tags') openTagsDialog();
          else if (id === 'space.export') void openSpaceExport();
        }}
      />
      <div class="side-sections">
        {#if view.filesFolded || view.mediaFolded}
          <div class="side-section" class:grow={!view.filesFolded}>{@render filesSection()}</div>
          <div class="side-section" class:grow={view.filesFolded && !view.mediaFolded}>{@render mediaSection()}</div>
        {:else}
          <Splitter
            orientation="vertical"
            panels={[
              { id: 'files', size: 100 - view.mediaShare, minSize: MEDIA_SHARE.files },
              { id: 'media', size: view.mediaShare, minSize: MEDIA_SHARE.min },
            ]}
            onSizeChange={(sizes) => view.setMediaShare(sizes[1])}
          >
            {#snippet panel(id)}
              <div class="side-section grow">
                {#if id === 'files'}{@render filesSection()}{:else}{@render mediaSection()}{/if}
              </div>
            {/snippet}
          </Splitter>
        {/if}
      </div>
    {:else if doc.path}
      <div class="not-in-space">
        <EmptyState title={t('tree.notInSpace')} body={t('tree.notInSpaceBody')} />
        <button type="button" class="bava-button" onclick={() => void openSpace(doc.path!.replace(/[\\/][^\\/]*$/, ''), true)}>{t('tree.openAsSpace')}</button>
      </div>
    {:else}
      <EmptyState title={t('file.noFolder')} body={t('file.noFolderBody')} mark />
    {/if}
  {/snippet}
  {#snippet document()}
    <div class="document-column">
      <div>
        {#if openHeld}<ClaimBar onStop={() => openRel && stopClaim(openRel)} />{/if}
        {#if editingTemplate}
          <TemplateBar group={editingTemplate.group} name={editingTemplate.name} onDone={() => void doneWithTemplate()} />
        {/if}
      </div>
      <DocumentPane
        bind:this={docPane}
        crumbs={pageCrumbs}
        spaceWidth={space.pageWidth}
        appWidth={settingsState.pageWidth}
        onEdit={() => {
          lastEditAt = Date.now();
          doc.touch();
          autosave.changed();
        }}
        onCounts={(counts) => (docCounts = counts)}
        onDuplicatePage={() => openRel && void duplicatePath(openRel)}
        onTrashPage={() => openRel && void userTrash(openRel)}
        onExportPage={() => void openPageExport()}
        onSaveTemplate={() => void saveAsTemplate(openRel)}
        isTemplate={editingTemplate !== null}
        onCopyText={(text) => void systemClipboard.setText(text)}
        here={space.root ? openRel : null}
        {mediaPlace}
        readIndex={(withText) => space.index(withText)}
        onFollow={(href) => void followLink(href)}
        onOpenPage={(path) => void openPath(space.absolute(path))}
        onChooseMedia={(kind) => void chooseMedia(kind)}
        onOpenFile={(href) => void openFromPage(href)}
        fileDetails={(root, path) => FileService.FileDetails(root, path)}
        fetchCard={async (address) => {
          // Pictures are kept only in the Space the page is in.
          const details = await SpaceService.FetchCard(space.root !== null && openRel !== null ? space.root : '', address);
          return details.error ? null : details;
        }}
        onPasteImage={() => void pasteImage()}
        onReplaceMedia={replaceMedia}
        onRenameAttachment={(name, next) =>
          void renameAttachment(name, next).then((refusal) => {
            if (refusal) notify(refusal);
          })}
        onRevealFile={(path) => void revealPath(path)}
        onAttachPoster={async (data, name) => {
          const result = await space.apply({ kind: 'attachData', data, name }, { refresh: false });
          if (result.error) notify(result.error);
          return result.error ? null : (result.name ?? null);
        }}
        onNotify={notify}
        embeds={embedContext}
        onCanvas={(what, at) => {
          if (what === 'embed') void pickFrame(at);
          else void openD2DiagramForPage();
        }}
      />
    </div>
  {/snippet}

  {#snippet canvas()}
    <div class="canvas-region" data-file-drop-target data-elements={published.elements.length} data-pictures={picturesLoading > 0 ? 'loading' : 'ready'} data-icons={iconsLoading > 0 ? 'loading' : 'ready'}>
      <div class="fill" bind:this={canvasHost}></div>
      {#if openHeld && !view.showsDocument}<div class="canvas-claim"><ClaimBar onStop={() => openRel && stopClaim(openRel)} /></div>{/if}
      {#if canvasFinding}
        <div class="canvas-find">
          <FindBar
            count={canvasFound.count}
            index={canvasFound.index}
            focus={canvasFindFocus}
            replace={false}
            look="floating"
            label={t('find.canvasLabel')}
            onFind={(text) => canvasFind(text)}
            onNext={() => stepCanvasFind(1)}
            onPrevious={() => stepCanvasFind(-1)}
            onClose={closeCanvasFind}
          />
        </div>
      {/if}
      {#if toolbar.visible}
        <div class="selection-toolbar">
          <SelectionToolbar
            styles={{
              fill: currentStyle(published, styleIds, 'fill'),
              stroke: currentStyle(published, styleIds, 'stroke'),
              color: currentStyle(published, styleIds, 'color'),
            }}
            brand={brandOf(published, styleIds)}
            colorLabel={colourIsIcons(published, styleIds) ? t('style.iconColor') : undefined}
            controls={toolbar.controls}
            properties={toolbarProperties}
            capacity={toolbarCapacity}
            onProperty={(key, value) => {
              // A code block at a new size re-wraps and grows to its code, in
              // the same step.
              setProperty(history, styleIds, key, value, key === 'fontSize' ? refit : undefined);
              // Which sizes it was chosen from: the code ones only for code alone.
              const codeSizes = toolbar.controls.some((control) => control.id === 'fontSize' && control.variant === 'code');
              newElementStyle.remember(key, value, codeSizes ? 'code' : 'text');
              commit();
              // A new language means new colours, and the language may not be
              // loaded yet.
              if (key === 'language') void highlightBlocks(history.current);
            }}
            keysFor={(id) => keysFor(menuSpec as MenuSpec, id, platform)}
            align={toolbar.align}
            distribute={toolbar.distribute}
            onApply={(key, swatch) => {
              applyStyle(history, styleIds, key, swatch);
              newElementStyle.remember(key, swatch);
              commit();
            }}
            onCommand={(id) => void dispatcher.dispatch({ id })}
            onMore={(anchor, overflow) => openContextMenu(anchor, overflow)}
            lineActions={toolbar.lineActions}
            onLine={onLineAction}
            showMore={!drawingByClicks}
          />
        </div>
      {/if}
      <!-- The AI holds the page: nothing to draw with until it lets go. -->
      {#if !openReadOnly}
        <ToolRail
          active={tools.active}
          {insertOpen}
          onSelect={(tool) => {
            insertOpen = false;
            tools.activate(tool);
          }}
          onInsert={() => (insertOpen ? closeInsertPanel() : openInsertPanel())}
          locked={tools.locked}
          onLock={() => tools.toggleLock()}
        />
      {/if}
      {#if insertOpen && !openReadOnly}
        <div class="insert-panel">
          <InsertPanel
            {insert}
            icons={iconPicker}
            library={iconLibrary}
            dark={theme.resolved === 'dark'}
            onOutcome={(outcome) => {
              if (outcome.type === 'icon') placeIcon(outcome.icon);
              if (outcome.type === 'choose') tools.activate(outcome.tool);
              if (outcome.type === 'command' && outcome.id === 'd2Diagram') openD2DiagramDialog();
              if (outcome.type === 'command' && outcome.id === 'picture') void insertPicture();
              closeInsertPanel();
            }}
          />
        </div>
      {/if}
      <CanvasControls
        {zoom}
        onZoom={(direction) => zoomTo(viewport.zoom * (direction === 1 ? 1.2 : 1 / 1.2))}
      />
    </div>
  {/snippet}
</Shell>
</div>

<!--
  Always mounted, so closing never reads props from state already cleared:
  that threw at a running window.
-->
<D2DiagramDialog
  open={d2DiagramOpen}
  source={DIAGRAM_STARTER}
  preview={d2DiagramClient.state.svg}
  errors={d2DiagramClient.state.errors}
  pending={d2DiagramClient.state.pending}
  shapes={d2DiagramClient.state.layout.shapes.length}
  iconsMissing={d2IconsMissing}
  engine={d2DiagramDialog.engine}
  direction={d2DiagramDialog.direction}
  onEngine={(next) => d2DiagramDialog.setEngine(next)}
  onDirection={(next) => d2DiagramDialog.setDirection(next)}
  isReserved={reservedByMenu(menuSpec as MenuSpec, platform)}
  onSource={(next) => d2DiagramDialog.setSource(next)}
  onInsert={insertD2Diagram}
  onOpenChange={(next) => {
    d2DiagramOpen = next;
  }}
/>

{#if zipExport?.kind === 'page'}
  <PageExportDialog
    open={true}
    pageName={zipExport.page.replace(/^.*\//, '').replace(/\.md$/i, '')}
    plan={zipExport.plan}
    paper={defaultPaper(navigator.language)}
    pdf={zipExport.pdf ?? null}
    formats={zipExport.loose ? ['pdf'] : ['pdf', 'zip']}
    onExport={() => void writeZip()}
    onExportPdf={(choice) => void writePdf(choice)}
    onClose={() => (zipExport = null)}
  />
{:else if zipExport?.kind === 'space'}
  <SpaceExportDialog
    open={true}
    spaceName={space.name}
    folders={zipExport.folders}
    target={zipExport.target}
    plan={zipExport.plan}
    formats={['pdf', 'zip']}
    paper={defaultPaper(navigator.language)}
    pdf={zipExport.preview ?? null}
    drawing={zipExport.drawing ?? null}
    writing={zipExport.writing ?? null}
    printing={zipExport.printing ?? null}
    onCancel={() => {
      runningZip?.cancel();
      runningPdf?.cancel();
    }}
    onTarget={(folder) => void chooseZipTarget(folder)}
    onExport={() => void writeZip()}
    onExportPdf={(choice) => void writeSpacePdf(choice)}
    onClose={() => (zipExport = null)}
  />
{/if}

{#if importing}
  <ImportDialog
    open={true}
    source={importing.source}
    folders={importing.folders}
    into={importing.into}
    plan={importing.plan}
    progress={importing.progress}
    onInto={(folder) => void chooseImportInto(folder)}
    onImport={() => void runImport()}
    onCancel={() => runningImport?.cancel()}
    onClose={() => (importing = null)}
  />
{/if}

<ExportDialog
  open={exporter.isOpen}
  hasSelection={selectedIds.length > 0}
  settings={exporter.settings}
  preview={exportPreview}
  onSettings={(change) => exporter.change(change)}
  onExport={(format) => void exporter.exportAs(format)}
  onCopy={() => void exporter.copy()}
/>

<ContextMenu
    items={contextMenu?.items ?? []}
    open={contextMenu !== null}
    anchor={contextMenu?.anchor ?? null}
    onSelect={(id) => {
      contextMenu = null;
      if (id === EMBED_IN_DOCUMENT) {
        void embedSelectedFrame();
        return;
      }
      // A control that did not fit the toolbar row acts from the menu; every
      // other entry is a command the native menu has too.
      const choice = parseOverflowId(id);
      if (choice?.kind === 'property') {
        setProperty(history, styleIds, choice.key, choice.value, choice.key === 'fontSize' ? refit : undefined);
        const codeSizes = toolbar.controls.some((control) => control.id === 'fontSize' && control.variant === 'code');
        newElementStyle.remember(choice.key, choice.value, codeSizes ? 'code' : 'text');
      } else if (choice?.kind === 'style') {
        applyStyle(history, styleIds, choice.key, choice.swatch);
        newElementStyle.remember(choice.key, choice.swatch);
      } else {
        void dispatcher.dispatch({ id });
        return;
      }
      commit();
    }}
    onOpenChange={(open) => {
      if (!open) contextMenu = null;
    }}
  />

{#if tagFilterAt}
  <TagFilter
    at={tagFilterAt}
    tags={tagCounts}
    chosen={chosenTags}
    onToggle={toggleTag}
    onMenu={(tag, anchor) => {
      tagMenuFor = tag;
      tagMenuOffer = tagMenuItems(tag);
      setTimeout(() => (tagMenu = { tag, anchor }));
    }}
    onManage={() => openTagsDialog()}
    onClose={() => (tagFilterAt = null)}
  />
{/if}

<ContextMenu
  items={tagMenuOffer}
  open={tagMenu !== null}
  anchor={tagMenu?.anchor ?? null}
  onSelect={(id) => {
    const tag = tagMenuFor;
    tagMenu = null;
    if (!tag) return;
    if (id === 'rename') openTagsDialog(tag);
    else if (id === 'delete') void changeTags([tag], null);
    else if (id.startsWith('merge:')) void changeTags([tag], id.slice('merge:'.length));
  }}
  onOpenChange={(open) => {
    if (!open) tagMenu = null;
  }}
/>

{#if savingTemplate}
  <SaveTemplateDialog
    open
    title={savingTemplate.page === null ? t('templates.newTitle') : t('templates.saveTitle')}
    name={savingTemplate.name}
    groups={[...new Set(templates.map((each) => each.group).filter((group) => group !== ''))]}
    refusal={savingTemplate.refusal}
    onSave={(name, group) => void saveTemplateAs(name, group)}
    onOpenChange={(open) => {
      if (!open) savingTemplate = null;
    }}
  />
{/if}

{#if templatesOpen}
  <TemplatesDialog
    open
    {templates}
    onNew={newTemplate}
    onEdit={(path) => void editTemplate(path)}
    onRename={(path, name) => void changeTemplate({ kind: 'renameTemplate', path, name })}
    onMove={(path, group) => void changeTemplate({ kind: 'moveTemplate', path, folder: group })}
    onDuplicate={(path) => void changeTemplate({ kind: 'duplicateTemplate', path })}
    onDelete={(path) => void deleteTemplate(path)}
    onOpenChange={(open) => (templatesOpen = open)}
  />
{/if}

{#if tagsDialog}
  <TagsDialog
    open
    tags={tagCounts}
    pages={new Set(tagUses.flatMap((use) => use.pages)).size}
    renaming={tagsDialog?.renaming ?? null}
    onRename={(tag, next) => void changeTags([tag], next)}
    onMerge={(tags, into) => void changeTags(tags, into)}
    onDelete={(tags) => void changeTags(tags, null)}
    onOpenChange={(open) => {
      if (!open) tagsDialog = null;
    }}
  />
{/if}

{#if framePicker}
  <FramePicker at={framePicker.at} groups={framePicker.groups} onPick={(frame, page) => void embedPicked(frame, page)} onClose={closeFramePicker} />
{/if}

{#if !launch.ready}
  <Splash status={t('launch.starting')} />
{/if}

<ShortcutsDialog
  bind:open={shortcutsOpen}
  title={t('shortcuts.title')}
  groups={shortcuts}
  onOpenChange={(open) => (shortcutsOpen = open)}
/>

<!--
  Keyed on the item shown: dismissing with Escape or a click outside sets the
  dialog's own open state to false, and a reused instance would then show the
  next queued item closed: invisible, and stuck.
-->
{#key errors.current}
{#if errors.current}
  <ErrorDialog
    open
    title={errorTitle[errors.current.kind]}
    body={t(bodyKeyFor(errors.current))}
    details={errors.current.details}
    onCopyDetails={(details) => void copyText(details, t('error.detailsCopied'))}
    onOpenLogs={() => void openLogsFolder()}
    onClose={() => errors.dismiss()}
  />
{/if}
{/key}

<AboutDialog bind:open={aboutOpen} {version} onOpenChange={(open) => (aboutOpen = open)} onLicences={() => void openLicences()} />
<LicencesDialog bind:open={licencesOpen} text={licencesText} onOpenChange={(open) => (licencesOpen = open)} />

{#if space.root}
  <MediaDialog
    open={mediaDialogOpen}
    items={mediaList}
    usageKnown={mediaUsageKnown}
    thumb={mediaThumb}
    onOpenChange={(open) => {
      mediaDialogOpen = open;
      if (open) void refreshMedia();
    }}
    onAdd={() => void addToMedia()}
    onRename={(name, next) => renameAttachment(name, next)}
    onDelete={(item) => void deleteMediaItem(item)}
    onReveal={(name) => void revealPath(`.bava/attachments/${name}`)}
    onOpenPage={(path) => {
      mediaDialogOpen = false;
      void openPath(space.absolute(path));
    }}
    onTrashUnused={() => void trashUnusedMedia()}
  />
{/if}

<TrashDialog
  bind:open={trashOpen}
  items={trashItems.map((item) => ({ ...item, size: formatBytes(item.size) }))}
  total={formatBytes(trashSize)}
  onRestore={(id) => void restoreItem(id)}
  onDelete={(id) => void deleteItem(id)}
  onEmpty={() => void emptyTrash()}
  onOpenChange={(open) => (trashOpen = open)}
/>

{#if space.root}
  <SpaceSettingsDialog
    bind:open={spaceSettingsOpen}
    name={space.name}
    root={space.root}
    pageWidth={(space.pageWidth as '' | 'narrow' | 'wide' | 'full') ?? ''}
    onSave={(changes) => {
      const save = () => saveSpaceSettings(changes, { setWidth: setSpacePageWidth, rename: renameSpace });
      // A new name takes its turn now, with a width saved before it: no other
      // Space can show in between and be the one renamed.
      void (changes.name === undefined ? save() : queued(save));
    }}
    onReveal={() => void revealPath()}
    onOpenChange={(open) => (spaceSettingsOpen = open)}
  />
{/if}

<NewSpaceDialog
  bind:open={newSpaceOpen}
  location={newSpaceLocation}
  onChooseLocation={() => void chooseNewSpaceLocation()}
  onCreate={(name) => createNewSpace(name)}
  onOpenChange={(open) => (newSpaceOpen = open)}
/>

<ContextMenu
  items={treeMenu(null, (key) => t(key as MessageKey), fromTemplate)}
  open={filesMenuAt !== null}
  anchor={filesMenuAt}
  onSelect={(id) => {
    filesMenuAt = null;
    if (id === 'tree.newPage') afterMenu = () => void newPage();
    else if (id === 'tree.newFolder') afterMenu = newFolder;
    else if (id.startsWith(TEMPLATE_ITEM)) afterMenu = () => startFromTemplate(id.slice(TEMPLATE_ITEM.length), folderOf(openRel));
  }}
  onClosed={runAfterMenu}
  onOpenChange={(open) => {
    if (!open) filesMenuAt = null;
  }}
/>

<ContextMenu
  items={treeMenu(treeMenuKind, (key) => t(key as MessageKey), fromTemplate)}
  open={treeMenuAt !== null}
  anchor={treeMenuAt?.anchor ?? null}
  onSelect={onTreeMenu}
  onOpenChange={(open) => {
    if (!open) treeMenuAt = null;
  }}
  onClosed={runAfterMenu}
/>

{#if searchOpen}
  <SearchPalette
    query={spaceSearch.query}
    hits={spaceSearch.hits}
    more={spaceSearch.more}
    failed={spaceSearch.failed}
    highlighted={spaceSearch.highlighted}
    onQuery={(query) => spaceSearch.setQuery(query)}
    onMove={(by) => spaceSearch.move(by)}
    onChoose={(hit) => void openHit(hit)}
    onClose={closeSearch}
  />
{/if}

{#if paletteOpen}
  <CommandPalette
    query={paletteQuery}
    groups={paletteList}
    highlighted={paletteRow}
    onQuery={(query) => {
      paletteQuery = query;
      paletteHighlighted = 0;
    }}
    onMove={(by) => (paletteHighlighted = Math.max(0, Math.min(paletteRows - 1, paletteRow + by)))}
    onRun={(id) => void runFromPalette(id)}
    onClose={closePalette}
  />
{/if}

{#if confirming}
  <ConfirmDialog
    open
    title={confirming.title}
    body={confirming.body}
    options={[
      { value: 'cancel', label: t('file.cancel') },
      { value: 'yes', label: confirming.yes, tone: confirming.danger ? 'danger' : 'primary' },
    ]}
    onChoose={(choice) => {
      const pending = confirming;
      confirming = null;
      pending?.resolve(choice === 'yes');
    }}
  />
{/if}

{#if outsideAsked}
  <ConfirmDialog
    open
    title={t('import.outside.title')}
    body={t('import.outside.body')}
    files={{ label: t('import.outside.files'), paths: outsideAsked.files }}
    options={[
      { value: 'cancel', label: t('import.outside.no') },
      { value: 'copy', label: t('import.outside.yes'), tone: 'primary' },
    ]}
    onChoose={(choice) => {
      const asked = outsideAsked;
      outsideAsked = null;
      asked?.resolve(choice === 'copy');
    }}
  />
{/if}

{#if prompt?.kind === 'unsaved'}
  <ConfirmDialog
    open
    title={t('file.unsaved.title')}
    body={unsavedBody(doc.path)}
    options={[
      { value: 'cancel', label: t('file.cancel') },
      { value: 'discard', label: t('file.unsaved.discard') },
      { value: 'save', label: t('file.unsaved.save'), tone: 'primary' },
    ]}
    onChoose={answer}
  />
{:else if removing}
  <ConfirmDialog
    open
    title={t('space.remove.title').replace('{name}', removing.name)}
    body={t('space.remove.body')}
    options={[
      { value: 'cancel', label: t('file.cancel') },
      { value: 'remove', label: t('space.remove.confirm'), tone: 'primary' },
    ]}
    check={removing.missing ? undefined : { label: t('space.remove.deleteData'), hint: t('space.remove.deleteDataHint') }}
    onChoose={(choice, checked) => {
      const pending = removing;
      removing = null;
      pending?.resolve({ remove: choice === 'remove', deleteData: checked });
    }}
  />
{:else if prompt?.kind === 'conflict'}
  <ConfirmDialog
    open
    title={t('file.conflict.title')}
    body={t('file.conflict.body')}
    options={[
      { value: 'cancel', label: t('file.cancel') },
      { value: 'reload', label: t('file.conflict.reload') },
      { value: 'overwrite', label: t('file.conflict.overwrite'), tone: 'primary' },
    ]}
    onChoose={answer}
  />
{/if}

<style>
  /* The Files section's heading in the side pane, with its Add menu. */
  .files-header {
    display: flex;
    align-items: center;
    gap: var(--space-1);
    padding: var(--space-2) var(--space-4) var(--space-1);
  }

  .files-fold {
    display: inline-flex;
    align-items: center;
    gap: var(--space-1);
    padding: 0;
    border: 0;
    background: transparent;
    color: var(--color-text-muted);
    font: inherit;
    border-radius: var(--radius-sm);
  }

  .files-fold:hover:not(:disabled) {
    background: var(--color-control-hover);
  }

  .files-fold:active:not(:disabled) {
    background: var(--color-control-active);
  }

  .files-fold:focus-visible {
    outline: var(--focus-ring-width) solid var(--color-focus-ring);
  }

  .files-chevron {
    display: inline-flex;
    transition: transform var(--duration-fast) var(--ease-out);
  }

  .files-chevron.folded {
    transform: rotate(-90deg);
  }

  .files-title {
    font-size: var(--text-label);
    font-weight: var(--weight-semibold);
    font-family: var(--font-label);
    letter-spacing: var(--tracking-label);
    text-transform: uppercase;
    color: var(--color-text-muted);
  }

  /* Files and Media share the side pane's height, either folding away. */
  .side-sections {
    display: flex;
    flex: 1;
    flex-direction: column;
    min-height: 0;
  }

  .side-section {
    display: flex;
    flex-direction: column;
    min-height: 0;
  }

  .side-section.grow {
    flex: 1;
    height: 100%;
  }

  .side-scroll {
    flex: 1;
    min-height: 0;
    overflow-y: auto;
  }

  .files-button {
    width: var(--size-row);
    height: var(--size-row);
    margin-inline-start: auto;
  }

  .files-button + .files-button {
    margin-inline-start: 0;
  }

  .files-button[aria-pressed='true'] {
    background: var(--color-selection);
    color: var(--color-text-primary);
  }

  /* The tags the tree is narrowed to, above it. */
  .tag-chips {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: var(--space-1);
    padding: 0 var(--space-2) var(--space-2);
  }


  .tag-clear {
    display: inline-flex;
    align-items: center;
    padding: 0;
    border: 0;
    background: none;
    font: inherit;
    cursor: pointer;
  }



  .tag-clear {
    padding: 0 var(--space-1);
    border-radius: var(--radius-sm);
    color: var(--color-accent);
    font-size: var(--text-meta);
  }

  .tag-clear:hover {
    background: var(--color-control-hover);
  }

  .tag-clear:active {
    background: var(--color-control-active);
  }

  .tag-clear:focus-visible {
    outline: var(--focus-ring-width) solid var(--color-focus-ring);
    outline-offset: var(--focus-halo-width);
  }

  .tag-count {
    flex-basis: 100%;
    color: var(--color-text-muted);
    font-size: var(--text-meta);
  }

  /* A loose page: the prompt to open its folder as a Space. */
  .not-in-space {
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: var(--space-3);
    padding-block-end: var(--space-6);
  }

  .fill {
    height: 100%;
  }

  .selection-toolbar {
    position: absolute;
    left: 50%;
    bottom: var(--space-4);
    z-index: var(--z-floating);
    transform: translateX(-50%);
  }

  .app {
    height: 100%;
  }

  /* Beside the rail: the rail's inset, its button width and a gap. */
  .insert-panel {
    position: absolute;
    top: var(--space-3);
    left: calc(var(--space-3) + var(--size-rail-button) + var(--space-2) * 2 + var(--space-2));
    z-index: var(--z-floating);
  }

  /* The bars over a page take their own height; the page fills the rest and
     scrolls inside itself, so the bars never scroll away. */
  .document-column {
    display: grid;
    grid-template-rows: auto minmax(0, 1fr);
    height: 100%;
  }

  .canvas-region {
    position: relative;
    height: 100%;
    background: var(--color-canvas-bg);
  }

  /* At the top right, clear of the tool rail on the left. */
  .canvas-find {
    position: absolute;
    top: var(--space-3);
    right: var(--space-3);
    z-index: var(--z-chrome);
  }

  /* Across the top of the canvas while the AI holds the page. */
  .canvas-claim {
    position: absolute;
    inset: 0 0 auto 0;
    z-index: var(--z-chrome);
  }
</style>
