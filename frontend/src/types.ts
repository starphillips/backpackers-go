export interface Countries {
    name: string,
    countryID: number,
    isActive: boolean
}

export interface Destinations {
    name: string,
    destinationID: number,
    countryID: number,
    latitude: number,
    longitude: number,
    minDays: number,
    maxDays: number,
    description: string,
    costLevel: number
}

export interface Tags {
    name: string,
    id: number
}

export interface DestinationTag {
    destinationID: number,
    tagID: number
}

export interface ActivityTag {
    activityID: number,
    tagID: number
}

export interface Activity {
    name: string,
    activityID: number,
    destinationID: number, 
    description: string,
    priceAverage: number
}