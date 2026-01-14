<script>
    import { onMount } from 'svelte';
    import { browser } from '$app/environment';

    let {
        activeEvents = [],
        activeMode = 'none',
        showEvents = true,
        politicMapLayers = []
    } = $props();
    let map;
    let mapContainer;
    let popup;

    // Mapping categories to external icon URLs
    const iconUrls = {
        conflict: 'https://img.icons8.com/?size=100&id=59341&format=png&color=FF0000',
        politics: 'https://img.icons8.com/?size=100&id=NUGvFNv46tut&format=png&color=000000', // scroll
        volcano: 'https://img.icons8.com/?size=100&id=0VBWYW-_NH7C&format=png&color=000000',
        discovery: 'https://img.icons8.com/?size=100&id=9672&format=png&color=000000', // compass
        construction: 'https://img.icons8.com/?size=100&id=33792&format=png&color=000000',
        religion: 'https://img.icons8.com/?size=100&id=BDRc9Kl1jR5v&format=png&color=000000', // pray
        culture: 'https://img.icons8.com/?size=100&id=22940&format=png&color=000000', // book
        technology: 'https://img.icons8.com/?size=100&id=20183&format=png&color=000000'
    };

    $effect(() => {
        const dataToRender = activeEvents;

        if (map && map.getSource('history-source')) {
            map.getSource('history-source').setData({
                type: "FeatureCollection",
                features: dataToRender.map(event => ({
                    type: "Feature",
                    geometry: { type: "Point", coordinates: [event.lng, event.lat] },
                    properties: { ...event }
                }))
            });
        }
    });

    $effect( () => {
        const features = politicMapLayers;

        if (map && map.getSource('political-source')) {
            map.getSource('political-source').setData({
                type: "FeatureCollection",
                features: features.map(event => ({
                    type: "Feature",
                    geometry: event.geometry,
                    properties: event.properties
                }))
            });
        }
    });

    $effect(() => {
        const activeModeRender = activeMode;
        if (map && map.isStyleLoaded()) {
            const isPolitical = activeModeRender === 'political';
            const isDensity = activeModeRender === 'density';

            // Hide country name on political view
            const baseCountryLabels = ['place_country_1', 'place_country_2'];
            baseCountryLabels.forEach(layerId => {
                if (map.getLayer(layerId)) {
                    map.setLayoutProperty(layerId, 'visibility', isPolitical ? 'none' : 'visible');
                }
            });

            // Handle Event Visibility (Icons & Clusters)
            const eventLayers = ['clusters', 'cluster-count', 'history-icons'];
            eventLayers.forEach(id => {
                if (map.getLayer(id)) {
                    map.setLayoutProperty(id, 'visibility', showEvents ? 'visible' : 'none');
                }
            });

            if (map.getLayer('political-fill')) map.setLayoutProperty('political-fill', 'visibility', isPolitical ? 'visible' : 'none');
            if (map.getLayer('custom-country-labels')) {
                map.setLayoutProperty('custom-country-labels', 'visibility', isPolitical ? 'visible' : 'none');
            }

            if (map.getLayer('density-heatmap')) map.setLayoutProperty('density-heatmap', 'visibility', isDensity ? 'visible' : 'none');
        }
    });

    onMount(async () => {
        if (browser) {
            const maplibregl = (await import('maplibre-gl')).default;
            import('maplibre-gl/dist/maplibre-gl.css');

            map = new maplibregl.Map({
                container: mapContainer,
                // Using a "Positron" or "Voyager" style usually removes clutter like equator lines
                style: 'https://basemaps.cartocdn.com/gl/positron-gl-style/style.json',
                center: [0, 20],
                zoom: 2
            });
            map.on('error', (e) => {
                console.error('MapLibre error:', e.error);
            });

            popup = new maplibregl.Popup({ closeButton: true, closeOnClick: true });

            map.on('load', async () => {
                // REMOVE GRID LINES (Equator/Tropic lines are often in the 'admin-0-boundary-disputed' or 'boundary' layers)
                // If your style has them, you can hide them by ID:
                const layers = map.getStyle().layers;
                layers.forEach(layer => {
                    if (layer.id.includes('grid') || layer.id.includes('border')) {
                        // map.setLayoutProperty(layer.id, 'visibility', 'none');
                    }
                });

                map.addSource('history-source', {
                    type: 'geojson',
                    cluster: true,
                    data: { type: "FeatureCollection", features: [] },
                    clusterMaxZoom: 17, // Max zoom to cluster points on
                    clusterRadius: 55 // Radius of each cluster when clustering points (in pixels)
                });

                map.addSource('political-source', {
                    type: 'geojson',
                    data: { type: "FeatureCollection", features: [] },
                });

                // LOAD ICONS INTO MAP MEMORY
                for (const [name, url] of Object.entries(iconUrls)) {
                    const image = await map.loadImage(url);
                    map.addImage(name, image.data);
                }

                // Add political border layer fill
                map.addLayer({
                    id: 'political-fill',
                    type: 'fill',
                    source: 'political-source',
                    layout: { 'visibility': 'none' },
                    paint: {
                        'fill-color': ['get', 'gwcolor'],
                        'fill-opacity': 0.6,
                        'fill-outline-color': '#ffffff'
                    }
                });

                map.addLayer({
                    id: 'custom-country-labels',
                    type: 'symbol',
                    source: 'political-source',
                    layout: {
                        'visibility': 'none',
                        'text-field': ['get', 'cntry_name'],
                        'text-font': ['Noto Sans Regular'],
                        'text-transform': 'uppercase',
                        'text-size': [
                            'interpolate', ['linear'], ['zoom'],
                            2, ['case', ['==', ['get', 'cntry_rank'], 1], 10, 0], // Rank 1 shows at size 10, others 0
                            4, ['case', ['<=', ['get', 'cntry_rank'], 2], 12, 0], // Rank 1 & 2 show, Rank 3 is 0
                            5, 14 // All ranks show at size 14
                        ],
                        'text-max-width': 8,
                        'text-padding': 10, // Prevents labels from overlapping each other
                        'symbol-avoid-edges': true
                    },
                    paint: {
                        'text-color': '#444',
                        'text-halo-color': '#ffffff',
                        'text-halo-width': 1.5
                    }
                });

                // ADD DENSITY HEATMAP LAYER (Uses existing history-source)
                map.addLayer({
                    id: 'density-heatmap',
                    type: 'heatmap',
                    source: 'history-source',
                    layout: { 'visibility': 'none' },
                    paint: {
                        'heatmap-weight': 1,
                        'heatmap-intensity': ['interpolate', ['linear'], ['zoom'], 0, 1, 9, 3],
                        'heatmap-color': [
                            'interpolate', ['linear'], ['heatmap-density'],
                            0, 'rgba(33,102,172,0)',
                            0.2, 'rgb(103,169,207)',
                            0.4, 'rgb(209,229,240)',
                            0.6, 'rgb(253,219,199)',
                            0.8, 'rgb(239,138,98)',
                            1, 'rgb(178,24,43)'
                        ],
                        'heatmap-radius': ['interpolate', ['linear'], ['zoom'], 0, 2, 9, 20]
                    }
                });

                // Layer cluster circle
                map.addLayer({
                    id: 'clusters',
                    type: 'circle',
                    source: 'history-source',
                    filter: ['has', 'point_count'], // Only show if this is a cluster
                    paint: {
                        'circle-color': '#51bbd6',
                        'circle-radius': 15,
                        'circle-stroke-width': 2,
                        'circle-stroke-color': '#fff'
                    }
                });

                // Layer Cluster Number
                map.addLayer({
                    id: 'cluster-count',
                    type: 'symbol',
                    source: 'history-source',
                    filter: ['has', 'point_count'],
                    layout: {
                        'text-field': '{point_count}',
                        'text-font': ['Open Sans Semibold'],
                        'text-size': 12
                    }
                });

                // TEXT LAYER (The zoom-dependent labels)
                map.addLayer({
                    id: 'history-icons',
                    type: 'symbol',
                    source: 'history-source',
                    filter: ['!', ['has', 'point_count']], // ONLY show if NOT a cluster
                    layout: {
                        'icon-image': ['get', 'category'],
                        'icon-size': [
                            'interpolate', ['linear'], ['zoom'],
                            2, 0.3,  // At zoom 2, icons are 30% size
                            10, 0.6  // At zoom 10, icons are 60% size
                        ],
                        'icon-allow-overlap': true,
                        'text-field': ['step', ['zoom'], '', 8, ['get', 'name']], // Show name at higher zoom
                        'text-offset': [0, 1.5],
                        'text-anchor': 'top'
                    }
                });

                // CLICK LISTENER
                map.on('click', 'history-icons', (e) => {
                    const coordinates = e.features[0].geometry.coordinates.slice();
                    const { year, name, description, image } = e.features[0].properties;

                    const content = `
                    <div style="padding: 5px; max-width: 200px;">
                      ${image ? `<img src="${image}" style="width:100%; border-radius:4px; margin-bottom:5px;"/>` : ''}
                      <h3 style="margin:0; font-size:16px;">${year} - ${name}</h3>
                      <p style="font-size:12px; color:#666;">${description}</p>
                    </div>
                  `;

                    popup.setLngLat(coordinates).setHTML(content).addTo(map);
                });

                map.on('click', 'clusters', async(e) => {
                    // 1. Get the feature from the click event
                    const features = map.queryRenderedFeatures(e.point, {
                        layers: ['clusters']
                    });

                    if (!features.length) return;

                    // 2. Extract the ID and the Source
                    const clusterId = features[0].properties.cluster_id;
                    const source = map.getSource('history-source');

                    // 3. The Callback Fix
                    const zoom = await source.getClusterExpansionZoom(clusterId);
                    map.easeTo({
                        center: features[0].geometry.coordinates,
                        zoom: zoom + 1,
                        duration: 400
                    });
                });

                // Change cursor on hover
                map.on('mouseenter', 'history-icons', () => map.getCanvas().style.cursor = 'pointer');
                map.on('mouseleave', 'history-icons', () => map.getCanvas().style.cursor = '');
                map.on('mouseenter', 'clusters', () => map.getCanvas().style.cursor = 'pointer');
                map.on('mouseleave', 'clusters', () => map.getCanvas().style.cursor = '');
            });
        }
    });
</script>

<div bind:this={mapContainer} class="map-canvas"></div>

<style>
    .map-canvas {
        width: 100%;
        height: 100%; /* This needs a parent with height */
        min-height: 100%; /* Force it */
        display: block;
    }
</style>