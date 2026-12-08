export const COMPARTIDO = 'Compartido';

/** Cómo se llama el comensal n: primero los adultos (Persona 1…), después los niños (Niño 1…); sin comensal, el plato es compartido. */
export function nombreComensal(n: number | null, personas: number, ninos: number) {
    if (n === null) return COMPARTIDO;
    const adultos = personas - ninos;
    return n <= adultos ? `Persona ${n}` : `Niño ${n - adultos}`;
}
