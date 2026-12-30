# Divisores canônicos e diferenciais

As formas diferenciais regulares em uma curva suave carregam a classe do divisor canônico, cujo grau é fixado pelo gênero. Localmente, um diferencial é escrito como f(t)dt e sua ordem é a ordem de f, de modo que as valorações dos diferenciais se comportam como as das funções. O espaço dos diferenciais holomorfos tem dimensão igual ao gênero, e suas dualidades se conectam a Riemann-Roch e à dualidade de Serre.

## Definições e hipóteses

Seja $C$ uma curva projetiva suave de gênero $g$ sobre um corpo algebricamente fechado $k$. Um diferencial racional $\omega$ em $C$ é localmente da forma
$$\omega=f(t)\,dt$$
onde $t$ é um uniformizante local em um ponto $P$ e $f\in k(C)$. A ordem de $\omega$ em $P$ é $v_P(\omega)=v_P(f)$ e o divisor é
$$\operatorname{div}(\omega)=\sum_{P\in C} v_P(\omega)P.$$
Um diferencial é holomorfo quando $v_P(\omega)\ge0$ para todo $P$, equivalentemente quando pertence a $H^0(C,\Omega^1_C)$.

**Definição.** Quaisquer dois diferenciais racionais não nulos diferem por uma função racional, logo todos os divisores de diferenciais racionais são linearmente equivalentes. Sua classe comum é a classe do divisor canônico, denotada $K_C$, e seu grau é $\deg K_C=2g-2$. O espaço dos diferenciais holomorfos tem dimensão $g=\dim_k H^0(C,\Omega^1_C)$.

## Teorema e demonstração

**Teorema.** Seja $C$ uma curva projetiva suave de gênero $g$ sobre um corpo algebricamente fechado. Então:
1. O grau de todo divisor canônico é $2g-2$.
2. A dimensão do espaço dos diferenciais holomorfos é $g$ e, mais geralmente, para qualquer divisor $D$ em $C$, $l(D)=\deg D+1-g+l(K_C-D)$.
3. Os resíduos de um diferencial racional somam zero em $C$.
4. Em $\mathbb{P}^1$ com coordenada afim $t$, o diferencial $dt$ tem divisor $-2[\infty]$, enquanto em uma curva elíptica um diferencial holomorfo não nulo tem divisor zero.

**Esboço da demonstração.** Escolha um diferencial racional não nulo $\omega$. Para qualquer função racional $f$, o divisor de $f\omega$ é $\operatorname{div}(f)+\operatorname{div}(\omega)$, e os divisores principais têm grau zero, logo todos os divisores canônicos compartilham o grau $\deg(\operatorname{div}(\omega))$. Para calcular o grau, aplique Riemann-Roch ao divisor de $\omega$: o espaço dos diferenciais holomorfos é $L(K_C)$ e tem dimensão $g$, o que, combinado com a dualidade, fornece o valor $2g-2$. Em $\mathbb{P}^1$, a coordenada local no infinito é $s=1/t$; como $dt=-s^{-2}ds$, o diferencial tem um polo de ordem dois no infinito e nenhum outro zero ou polo, logo seu divisor é $-2[\infty]$. Essa derivação conecta as ordens dos diferenciais à classe canônica e a Riemann-Roch. O teorema dos resíduos decorre da exatidão local do complexo de de Rham e da compacidade de $C$.

## Exemplo resolvido e modos de falha

**Exemplo resolvido.** Em $\mathbb{P}^1_k$ com coordenada $t=x_1/x_0$, o diferencial $\omega=dt$ é regular na carta afim $x_0\neq0$ e não tem zeros. No infinito, seja $s=1/t=x_0/x_1$; então $t=s^{-1}$ e $dt=-s^{-2}ds$, logo $v_\infty(dt)=-2$ e
$$\operatorname{div}(dt)=-2[\infty].$$
Como $g=0$, o grau canônico é $2\cdot0-2=-2$, o que confere com o cálculo. O espaço $H^0(\mathbb{P}^1,\Omega^1)$ é zero, pois um diferencial racional de grau $-2$ não pode ser holomorfo em todos os pontos.

**Contraexemplo.** Nem todo diferencial racional é holomorfo e, em uma curva racional, não há nenhum diferencial holomorfo não nulo. A forma $t\,dt$ em $\mathbb{P}^1$ tem um polo de ordem três no infinito: com $t=s^{-1}$, $t\,dt=s^{-1}(-s^{-2}ds)=-s^{-3}ds$, logo a ordem é $-3$. Portanto, $t\,dt$ não é holomorfo, apesar de ser um diferencial polinomial na reta afim. Diferenciais polinomiais em $\mathbb{A}^1$ podem adquirir polos no infinito e não se estender holomorficamente à completação projetiva.

**Erro comum.** Um estudante pode supor que o divisor canônico tem grau positivo por ser chamado de divisor, ou que todo diferencial é automaticamente holomorfo. Em $\mathbb{P}^1$, o grau canônico é $-2$, e $dt$ tem um polo de ordem dois no infinito. As formas diferenciais são seções de um fibrado de retas cujo sinal e grau devem ser verificados, e um diferencial holomorfo global deve satisfazer a condição de ausência de polos em todos os pontos, incluindo os pontos no infinito.

## Conceitos relacionados

Esta aula se baseia em divisores canônicos, gênero e fibrados de retas. Ela conduz à dualidade de Serre, à teoria de Hodge em curvas e à classificação de curvas por seus mergulhos canônicos.
