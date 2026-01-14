<script>
    import { Tween } from 'svelte/motion';
    import {cubicOut, linear} from 'svelte/easing';
    import Map from '$lib/Map.svelte';
    import historyData from '$lib/data.json';
    import politicalMapData from '$lib/political_map_high_def.json';

    // 1. Reactive State
    let currentYear = $state(1885);
    let isPlaying = $state(false);
    let showEvents = $state(true); // Toggleable
    let activeMode = $state('none'); // 'none', 'political', 'density' (Exclusive)
    let timer;

    // 2. Category State (Using an array for easier Svelte 5 reactivity)
    const categories = ['conflict', 'politics', 'volcano', 'discovery', 'construction', 'religion', 'culture', 'technology'];
    let selectedCategories = $state(['conflict', 'politics', 'volcano', 'discovery', 'construction', 'religion', 'culture', 'technology']);

    // 3. The Toggle Function
    function toggleCategory(cat) {
        if (selectedCategories.includes(cat)) {
            selectedCategories = selectedCategories.filter(c => c !== cat);
        } else {
            selectedCategories = [...selectedCategories, cat];
        }
    }

    // 4. Derived Data (The Filtered Dataset)
    const activeEvents = $derived(
        historyData.filter(event =>
            event.year <= currentYear &&
            selectedCategories.includes(event.category)
        )
    );

    // Data for Political and Density modes
    const politicMapLayers = $derived(
        politicalMapData.features.filter(event => currentYear >= event.properties.gwsyear && currentYear < event.properties.gweyear)
    );

    // 5. Year Display Tween
    const displayYear = new Tween(1886, {duration: 400, easing: cubicOut });
    $effect(() => { displayYear.set(currentYear); });

    // 6. Playback Logic
    function togglePlay() {
        isPlaying = !isPlaying;
        if (isPlaying) {
            timer = setInterval(() => {
                if (currentYear < 2024) currentYear++;
                else { isPlaying = false; clearInterval(timer); }
            }, 100);
        } else {
            clearInterval(timer);
        }
    }
</script>

<main>
    <div class="map-container">
        <Map {activeEvents} {activeMode} {showEvents} {politicMapLayers} />
    </div>

    <div class="layer-controls">
        <div class="control-group">
            <div>Overlays</div>
            <button
                    class:active={showEvents}
                    onclick={() => showEvents = !showEvents}
            >
                {showEvents ? '✅' : '⬜'} Show Events
            </button>
        </div>

        <div class="control-group">
            <div>Map Mode</div>
            <button class:active={activeMode === 'none'} onclick={() => activeMode = 'none'}>Standard</button>
            <button class:active={activeMode === 'political'} onclick={() => activeMode = 'political'}>Political</button>
            <button class:active={activeMode === 'density'} onclick={() => activeMode = 'density'}>Population</button>
        </div>
    </div>

    <div class="filter-panel">
        <h3>Historical Filters</h3>
        <div class="chip-container">
            {#each categories as cat}
                <button
                        class="chip"
                        class:active={selectedCategories.includes(cat)}
                        onclick={() => toggleCategory(cat)}
                >
                    {cat}
                </button>
                {/each}
        </div>
    </div>

    <div class="year-badge">
        {Math.floor(displayYear.current)}
    </div>

    <div class="controls">
        <div class="toolbar">
            <button onclick={togglePlay} class="play-btn">
                {isPlaying ? '⏸' : '▶'}
            </button>
        </div>
        <input type="range" min="1886" max="2024" bind:value={currentYear} />
    </div>
</main>

<style>
    .filter-panel {
        position: absolute;
        top: 2rem;
        left: 2rem;
        z-index: 30;
        background: rgba(255, 255, 255, 0.85);
        backdrop-filter: blur(8px);
        padding: 1.2rem;
        border-radius: 16px;
        box-shadow: 0 8px 32px rgba(0,0,0,0.1);
        width: 220px;
    }

    .chip-container { display: flex; flex-wrap: wrap; gap: 6px; }

    .chip {
        font-size: 0.75rem;
        padding: 6px 12px;
        border-radius: 20px;
        border: 1px solid #ddd;
        background: white;
        cursor: pointer;
        transition: all 0.2s cubic-bezier(0.4, 0, 0.2, 1);
    }

    .chip.active {
        background: #ff3e00;
        color: white;
        border-color: #ff3e00;
        box-shadow: 0 2px 8px rgba(255, 62, 0, 0.3);
    }

    .year-badge {
        position: absolute;
        top: 1rem;
        right: 2rem;
        font-size: 8rem;
        font-weight: 900;
        color: rgba(0, 0, 0, 0.25);
        pointer-events: none;
        z-index: 1;
        font-family: serif;
    }

    .controls {
        position: absolute;
        display: flex;
        bottom: 2rem;
        left: 50%;
        transform: translateX(-50%);
        z-index: 40;
        background: rgba(255, 255, 255, 0.3);;
        padding: 1rem 2rem;
        border-radius: 100px;
        box-shadow: 0 10px 40px rgba(0,0,0,0.15);
        width: 60%;
        gap: 10px;
        text-align: center;
    }
    input { width: 100%; }

    .toolbar { display: flex; align-items: center; }

    .play-btn {
        background: #000;
        color: #fff;
        border: none;
        padding: 0.4rem 1rem;
        border-radius: 50px;
        cursor: pointer;
        font-size: 0.9rem;
    }

    .map-container {
        position: absolute;
        inset: 0; /* This stretches it to fill the screen */
        width: 100vw;
        height: 100vh;
        background-color: #eee; /* Temporary color to see if the div exists */
    }

    .layer-controls {
        position: absolute;
        top: 2rem;
        right: 2rem;
        z-index: 50;
        background: white;
        padding: 1.5rem;
        border-radius: 12px;
        display: flex;
        flex-direction: column;
        gap: 1.5rem;
        box-shadow: 0 4px 20px rgba(0,0,0,0.15);
    }
    .control-group { display: flex; flex-direction: column; gap: 0.5rem; }
    .control-group label { font-weight: bold; font-size: 0.8rem; text-transform: uppercase; color: #666; }

    button {
        padding: 8px; border: 1px solid #ccc; background: white; cursor: pointer; border-radius: 4px;
    }
    button.active { background: #ff3e00; color: white; border-color: #ff3e00; }
</style>