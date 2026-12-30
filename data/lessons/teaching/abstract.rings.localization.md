# Localização

**Localização:** Dados $R$ e um conjunto multiplicativo $S$ (fechado sob multiplicação, $0 \notin S$), $S^{-1}R$ adjunta inversos para tudo em $S$: frações $r/s$ com as regras usuais de multiplicação cruzada. Localizar concentra o anel nos primos que evitam $S$.

## Resolvido: dividindo pela metade denominadores ímpares

Em $\mathbb Z[1/2]$, some $1/2 + 1/4$:
1. Denominador comum 4: $2/4 + 1/4$.
2. Soma: $3/4$.
3. Logo $1/2 + 1/4 = 3/4$ pela aritmética comum de frações, agora permitida dentro do anel.

Assim, a localização apenas permite as divisões em $S$; todo o resto é calculado normalmente.

## Resolvido: Z_(p) tem um único ideal maximal

Localize $\mathbb Z$ no complemento de $(p)$:
1. Os denominadores permitidos são inteiros não divisíveis por $p$.
2. Todo elemento fora de $p\mathbb Z_{(p)}$ é uma unidade (numerador e denominador ambos primos com $p$).
3. Os não unidades formam o único ideal $p\mathbb Z_{(p)}$, portanto local, com um único ideal maximal.

Assim, descartar os primos fora de $(p)$ colapsa a estrutura de ideais a um único ponto.

## Frações como localização

O corpo de frações de um domínio é a localização em todos os elementos não nulos: $S = R \setminus \{0\}$. Inverter tudo o que é possível deixa um corpo.
