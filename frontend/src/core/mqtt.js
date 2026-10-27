const getMqttUrl = () => {
    if (window.location.protocol === 'https:') {
        return `wss://${window.location.hostname}:${window.location.port}/websocket`;
    } else {
        return `ws://${window.location.hostname}:${window.location.port}/websocket`;
    }
}

export {getMqttUrl};