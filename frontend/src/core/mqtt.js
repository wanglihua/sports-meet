const getMqttUrl = () => {
    if (window.location.protocol === 'https:') {
        return `wss://${window.location.hostname}:8082`;
    } else {
        return `ws://${window.location.hostname}:8082`;
    }
}

export {getMqttUrl};