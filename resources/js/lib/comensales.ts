/** Cómo se llama el comensal n: primero los adultos (C1, C2…), después los niños (Niño 1…). */
export function nombreComensal(n: number | null, personas: number, ninos: number) {
    if (n === null) return 'Mesa';
    const adultos = personas - ninos;
    return n <= adultos ? `C${n}` : `Niño ${n - adultos}`;
}
