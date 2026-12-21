import type { ReactNode } from "react"

// interface image {
//     src: string, 
//     alt: string
// }

type HeaderProps = {
    image: {
        src: string, 
        alt: string
    };
    children: ReactNode;
}

export default function Header({image, children}: HeaderProps) {
    return <article>
        <div>
            <img src={image.src} alt={image.alt}/>
            <p>{children}</p>
        </div>


    </article>
}