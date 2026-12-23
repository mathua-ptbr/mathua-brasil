# Estrelas e barras

**Estrelas e barras:** O número de soluções inteiras não negativas de $x_1+\cdots+x_k=n$ é $\binom{n+k-1}{k-1}$: disponha $n$ estrelas e $k-1$ barras em uma linha, e as barras dividem as estrelas em $k$ caixas. Isso também conta as distribuições de $n$ objetos idênticos em $k$ caixas distintas.

## Resolvido: x1+x2 = 3

Liste todas as soluções não negativas diretamente:
1. $x_1$ pode ser 0, 1, 2 ou 3, forçando $x_2=3,2,1,0$: pares $(3,0),(2,1),(1,2),(0,3)$.
2. Isso dá 4 soluções, e a fórmula fornece $\binom{3+2-1}{2-1}=\binom{4}{1}=4$.
3. Cada solução é uma colocação de uma única barra entre 4 posições: $3\star|\star$, $\star\star|\star\star$ a menos da ordenação.

Assim, uma barra cortando uma linha de 3 estrelas enumera cada solução exatamente uma vez.

## Resolvido: 4 bolas idênticas em 3 caixas

Codifique cada distribuição como estrelas e barras:
1. Escreva 4 estrelas $\star\star\star\star$ e 2 barras dividindo-as em 3 grupos, por exemplo $\star\star||\star\star$ significa 2, 0, 2.
2. Cada arranjo é uma escolha de 2 posições de barra entre $4+2=6$ posições.
3. Contagem: $\binom{6}{2}=15$ distribuições.

Assim, bolas idênticas em caixas distintas é $\binom{n+k-1}{k-1}$ com $n=4$, $k=3$.

## Resolvido: soluções positivas de x1+x2+x3 = 5

Exija $x_i\ge1$ e faça a mudança para o caso não negativo:
1. Defina $y_i=x_i-1$, de modo que $y_i\ge0$ e $y_1+y_2+y_3=5-3=2$.
2. Soluções não negativas em 3 variáveis: $\binom{2+3-1}{3-1}=\binom{4}{2}=6$.
3. Cada solução em $y$ corresponde a exatamente uma solução em $x$ ao somar 1 de volta.

Assim, as soluções positivas de $k$ variáveis cuja soma é $n$ totalizam $\binom{n-1}{k-1}$.
