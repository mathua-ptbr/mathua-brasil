# Topologia quociente

**Topologia quociente:** Para uma sobrejeção $q:X\to Y$ em que $Y=X/\sim$ reúne as classes de equivalência, um conjunto $U$ em $Y$ é aberto exatamente quando sua pré-imagem $q^{-1}(U)$ é aberta em $X$. É a topologia mais fina que torna $q$ contínua.

## Resolvido: a circunferência a partir de um intervalo

Cole as extremidades de $X=[0, 1]$ por $0\sim 1$:

1. Os pontos estritamente no interior são levados a conjuntos unitários; a classe $\{0, 1\}$ torna-se um único ponto $p$.
2. Uma vizinhança de $p$ puxa de volta para $[0, e)$ união com $(1-e, 1]$ para algum $e$ pequeno, aberta na direção da classe em ambas as extremidades.
3. Enviar $t$ ao ângulo $2\pi t$ faz corresponder essas vizinhanças a arcos em torno da circunferência.

Assim, o quociente $X/\sim$ é homeomorfo a $S^1$: colar as extremidades fecha o intervalo em um laço.

## Resolvido: a aplicação quociente é contínua

Verifique $q:X\to X/\sim$ contra a definição:

1. Tome qualquer $U$ aberto no quociente $X/\sim$.
2. Pela regra que define a topologia, $q^{-1}(U)$ é aberta em $X$ exatamente quando $U$ é considerada aberta.
3. Logo, as pré-imagens de abertos são abertas, o que é a continuidade.

Portanto $q$ é contínua por construção: a topologia em $Y$ é escolhida como a mais fina que torna $q$ contínua.

## Quando o quociente não é de Hausdorff

Contraia o conjunto não fechado $(0, 1]$ dentro de $X=[0, 2]$ a um ponto $p$:

1. A classe $p$ tem vizinhanças que puxam de volta para abertos que contêm todo o $(0, 1]$.
2. Qualquer vizinhança desse tipo também alcança em direção ao 0, de modo que toda vizinhança de $p$ intersecta toda vizinhança da classe $\{0\}$.
3. Assim, $p$ e $\{0\}$ não admitem vizinhanças disjuntas: o quociente não é de Hausdorff.

Portanto, quocientes de espaços agradáveis podem ter comportamento ruim: contrair um conjunto não fechado destrói a separação.
