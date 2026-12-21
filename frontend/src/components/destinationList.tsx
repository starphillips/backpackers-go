import Destination from "./destination";
import { type Destination as dest} from '../App.tsx'

type DesinationListProps = {
    destination: dest[]
}; 

export default function DestinationList({destination}: DesinationListProps) {
    return (<ul>
        {destination.map((destination) => (
            <li key = {destination.id}>
                <Destination title={destination.name}>
                <p>{destination.days}</p>
                </Destination>
            </li>
        ))}
    </ul>
    );
}