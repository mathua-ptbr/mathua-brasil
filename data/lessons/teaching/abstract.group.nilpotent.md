# Grupos Nilpotentes

**Grupo nilpotente:** $G$ é nilpotente se sua série central ascendente atinge $G$ em um número finito de passos; equivalentemente, é o produto direto de seus subgrupos de Sylow. O conceito de nilpotente situa-se estritamente entre abeliano e solúvel.

## Resolvido: um grupo de ordem 8

Tome $|G| = 8 = 2^3$:
1. $G$ é um 2-grupo: seu único primo é 2.
2. $p$-grupos finitos são nilpotentes (centro não trivial, induz-se para cima).
3. Logo, todo grupo de ordem 8 é nilpotente, sem necessidade de análise adicional.

Assim, apenas a ordem ser potência de primo já força a nilpotência; a estrutura de Sylow é trivial.

## Resolvido: contando Sylows na ordem 12

Um grupo nilpotente de ordem $12 = 2^2 \cdot 3$:
1. Nilpotente significa que todo Sylow é normal, portanto único: um 2-subgrupo de Sylow, um 3-subgrupo de Sylow.
2. Dois subgrupos de Sylow no total, contra até $3 + 4 = 7$ em um grupo não nilpotente de ordem 12.
3. Logo, a nilpotência reduz a combinatória de Sylow ao mínimo.

Assim, a unicidade dos Sylows é a face utilizável da nilpotência: conte-os, e há exatamente dois.

## Estritamente entre

Abeliano implica nilpotente (classe 1: $A_3$ tem classe 1), nilpotente implica solúvel. $S_3$ é solúvel mas não nilpotente; as inclusões são estritas em ambos os sentidos.
