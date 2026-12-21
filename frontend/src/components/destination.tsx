// interface DestinationProps {
//     title: string, 
//     description: string
// }

import type { PropsWithChildren } from "react"

type DestinationProps = PropsWithChildren<{title: string}>;

export default function Destination({title, children}: DestinationProps) {
    return <article>
        <div>
            <h2>{title}</h2>
            <p>{children}</p>
        </div>
        <button>Delete</button>
    </article>
}

