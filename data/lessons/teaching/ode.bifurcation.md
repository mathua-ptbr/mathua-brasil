# Bifurcações em EDOs Não Lineares

**Bifurcação:** uma mudança qualitativa no retrato de fase quando um parâmetro $\mu$ cruza um valor crítico, alterando o número ou a estabilidade dos equilíbrios. O quadro acima do limiar não é uma continuação do quadro abaixo dele.

## Resolvido: criação sela-nó

Tome $x' = \mu - x^2$ com $\mu = 4$:
1. Faça $4 - x^2 = 0$, então os equilíbrios ficam em $x = 2$ e $x = -2$.
2. Entre as raízes $x' > 0$ (o fluxo se move para a direita); fora delas $x' < 0$ (o fluxo se move para a esquerda). Assim, $x = 2$ atrai apenas pela esquerda, e $x = -2$ repele apenas para a direita.
3. Baixe para $\mu = -1$: então $x' = -1 - x^2 < 0$ em toda parte, de modo que não há equilíbrio algum.

Portanto, a sela-nó em $\mu = 0$ cria dois equilíbrios a partir de nenhum, à medida que $\mu$ se torna positivo.

## Resolvido: ramos de forquilha

Tome $x' = \mu x - x^3$ com $\mu = 1$:
1. Fatore $x(1 - x^2) = 0$: equilíbrios em $x = 0$, $x = 1$ e $x = -1$.
2. Para $x$ positivo grande o termo cúbico domina e $x' < 0$; verificando o sinal em cada intervalo, obtém-se $x = 0$ instável, enquanto $x = 1$ e $x = -1$ são estáveis.
3. Baixe para $\mu = -1$: então $x' = -x - x^3$ tem o sinal de $-x$ em toda parte, de modo que apenas $x = 0$ permanece, e ele é estável.

Portanto, a forquilha em $\mu = 0$ divide um equilíbrio estável em um instável mais dois ramos estáveis em $\pm\sqrt{\mu}$, a forma normal da quebra de simetria.

## Quando o retrato muda

A sela-nó cria ou destrói pares, a transcrítica ($x' = \mu x - x^2$) troca a estabilidade entre dois equilíbrios que se cruzam, a forquilha divide um em três, e a de Hopf faz nascer um ciclo limite quando um par complexo cruza o eixo imaginário. Em todos os casos o teste é o mesmo: contar os equilíbrios e ler os sinais do fluxo em cada lado do limiar.
