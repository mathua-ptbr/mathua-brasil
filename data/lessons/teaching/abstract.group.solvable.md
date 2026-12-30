# Grupos Solúveis

**Grupo solúvel:** $G$ é solúvel se possui uma série subnormal até 1 com quocientes abelianos, equivalentemente, a série derivada $G \rhd G' \rhd G'' \rhd \cdots$ atinge 1. A solubilidade é o que torna polinômios solúveis por radicais.

## Resolvido: S_3 é solúvel em dois passos

Execute a série derivada de $S_3$:
1. $S_3' = A_3$: os comutadores de permutações são exatamente as pares.
2. $A_3$ é abeliano (cíclico de ordem 3), logo $A_3' = 1$.
3. Dois passos atingem 1: $S_3$ é solúvel, com série $1 \lhd A_3 \lhd S_3$ e quocientes abelianos de ordens 3 e 2.

Assim, a solubilidade é testemunhada por uma série curta explícita, não por uma propriedade abstrata.

## Resolvido: S_5 não é solúvel

Suponha que $S_5$ tivesse uma série de quocientes abelianos:
1. O único subgrupo normal próprio não trivial de $S_5$ é $A_5$ (simplicidade).
2. Qualquer série deve passar por $A_5$, cujos únicos quocientes são ele mesmo (não abeliano) e 1.
3. Nenhum quociente abeliano pode aparecer: $S_5$ não é solúvel e é por isso que as quínticas resistem aos radicais.

Assim, a simplicidade bloqueia a solubilidade: sem nenhum ponto abeliano para avançar, a série não pode existir.

## p-grupos são solúveis

$p$-grupos finitos são nilpotentes, portanto solúveis. A direção difícil da teoria de Galois é que $S_n$ para $n \ge 5$ quebra o padrão.
