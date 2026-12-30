# Teorema do círculo de Lee-Yang e analiticidade da energia livre

Uma transição de fase em mecânica estatística é um ponto de não analiticidade da pressão limite $\psi(\beta, h) = \lim_{|\Lambda| \to \infty} \frac{1}{|\Lambda|}\ln Z_\Lambda(\beta, h)$. Como toda função de partição de volume finito $Z_\Lambda(\beta, h)$ é um polinômio estritamente positivo na fugacidade $z = e^{-2\beta h}$ para $h$ real, ela nunca pode se anular no eixo real positivo! Em 1952, Lee e Yang explicaram como singularidades agudas ainda emergem no limite termodinâmico: os zeros complexos de $Z_\Lambda(z)$ acumulam-se sobre o eixo real quando $|\Lambda| \to \infty$. Surpreendentemente, para qualquer modelo de Ising ferromagnético em qualquer grafo finito, o **teorema do círculo de Lee-Yang** prova que TODO zero complexo de $Z_\Lambda(z)$ está estritamente sobre a circunferência unitária $|z| = 1$ — provando instantaneamente que a energia livre é real-analítica para todos os campos magnéticos não nulos $h \neq 0$!

## Polinômios de fugacidade e zeros complexos da função de partição

Considere um modelo de Ising ferromagnético em um grafo finito $(\Lambda, E)$ com $N = |\Lambda|$ sítios, acoplamentos de par $J_{xy} \ge 0$ e campo magnético uniforme $h \in \mathbb{C}$ (definindo $z = e^{-2\beta h}$). Fatorando o peso do estado fundamental todos-mais $e^{\beta h N + \beta \sum J_{xy}}$, converte-se a função de partição em um **polinômio de Lee-Yang** de grau $N$ em $z$:
$$P_\Lambda(z) = e^{-\beta h N} Z_\Lambda(\beta, h) = \sum_{S \subset \Lambda} z^{|S|} \exp\!\left(\beta\sum_{\{x,y\} \in E} J_{xy}\sigma_x^{(S)}\sigma_y^{(S)}\right),$$
onde $S = \{x \in \Lambda : \sigma_x = -1\}$ é o conjunto de spins para baixo. Pela simetria de inversão de spin, $P_\Lambda$ é palindrômico: $z^N P_\Lambda(1/z) = P_\Lambda(z)$. Se uma raiz $z_k$ está sobre a circunferência unitária $|z_k| = 1$, então $z_k = e^{i\theta_k}$ corresponde a um campo magnético puramente imaginário $h_k = -\frac{i\theta_k}{2\beta}$.

## O teorema do círculo de Lee-Yang

O teorema do círculo de Lee-Yang prova que, sempre que todos os acoplamentos de par são ferromagnéticos ($J_{xy} \ge 0$), toda raiz $z_1, \dots, z_N \in \mathbb{C}$ do polinômio multivariado $P_\Lambda(z_1, \dots, z_N)$ (e, portanto, do polinômio univariado $P_\Lambda(z)$) satisfaz $|z_k| = 1$. Em particular, $P_\Lambda(z)$ tem **zero raízes** dentro do disco unitário aberto $|z| < 1$ ($\operatorname{Re} h > 0$) e **zero raízes** fora do disco unitário fechado $|z| > 1$ ($\operatorname{Re} h < 0$), uniformemente para TODOS os grafos finitos $\Lambda$ e TODOS os $\beta > 0$!

## Teorema de Vitali e analiticidade para h != 0

Como $\psi_\Lambda(\beta, h) = \frac{1}{|\Lambda|}\ln Z_\Lambda(\beta, h)$ é uma sequência de funções holomorfas no semiplano direito livre de zeros $\{\operatorname{Re} h > 0\}$ (e no semiplano esquerdo $\{\operatorname{Re} h < 0\}$) que é localmente uniformemente limitada e converge sobre o eixo real, o **teorema da convergência de Vitali** prova que o limite termodinâmico $\psi(\beta, h)$ é **holomorfo** em $\{\operatorname{Re} h \neq 0\}$! Consequentemente, nenhum modelo de Ising ferromagnético em QUALQUER dimensão pode ter uma transição de fase em qualquer campo magnético não nulo $h \neq 0$!

## Definição

Para um modelo de Ising ferromagnético finito em $\Lambda$ ($|\Lambda| = N$) com $J_{xy} \ge 0$ e $\beta > 0$, defina $A_{xy} = e^{-2\beta J_{xy}} \in (0, 1]$ e $z_x = e^{-2\beta h_x} \in \mathbb{C}$. O **polinômio de Lee-Yang** é
$$P_\Lambda(z_1, \dots, z_N) = \sum_{S \subset \Lambda} \left(\prod_{x \in S} z_x\right) \left(\prod_{x \in S,\, y \notin S} A_{xy}\right),$$
e sua especialização univariada no campo uniforme $z_x \equiv z$ é $P_\Lambda(z) = \sum_{k=0}^N c_k z^k$.

## Teorema

**Teorema do Círculo de Lee-Yang.** Seja $A_{xy} = A_{yx} \in [-1, 1]$ para todos $1 \le x < y \le N$ (em particular $A_{xy} = e^{-2\beta J_{xy}} \in (0, 1]$ para acoplamentos ferromagnéticos $J_{xy} \ge 0$). Então:
1. Se $|z_x| < 1$ para todo $x \in \Lambda$ (ou $|z_x| > 1$ para todo $x$), então $P_\Lambda(z_1, \dots, z_N) \neq 0$.
2. Toda raiz do polinômio univariado $P_\Lambda(z)$ está estritamente sobre a circunferência unitária $|z| = 1$.
3. Consequentemente, para qualquer modelo de Ising ferromagnético em $\mathbb{Z}^d$, a pressão limite $\psi(\beta, h)$ é real-analítica em $h$ em $(-\infty, 0) \cup (0, \infty)$ para todo $\beta > 0$.

## Demonstração

Provamos (1) para o caso univariado e multivariado via o lema de contração de Asano (provando primeiro o caso base chave de 2 spins e o passo de contração).

*Caso base ($N = 2$)*: Com um único peso de aresta $a = A_{12} \in (0, 1]$, $P(z_1, z_2) = 1 + a z_1 + a z_2 + z_1 z_2$. Suponha $P(z_1, z_2) = 0$ com $|z_1| < 1$ e $|z_2| < 1$. Resolvendo para $z_2$, obtém-se
$$z_2 = -\frac{1 + a z_1}{a + z_1}.$$
Como $a \in (0, 1]$, a transformação de Möbius $f(w) = -\frac{1 + a w}{a + w}$ leva a circunferência unitária $|w| = 1$ na circunferência unitária ($|f(e^{i\theta})| = |e^{-i\theta}\frac{1 + a e^{i\theta}}{1 + a e^{-i\theta}}| = 1$) e leva $w = 0$ em $f(0) = -1/a$ com $|f(0)| = 1/a \ge 1$! Pelo princípio do módulo máximo aplicado a $1/f(w)$, $|w| < 1 \implies |f(w)| \ge 1$ (estritamente $> 1$ se $a < 1$ e $= 1$ se $a = 1$). Assim, $|z_1| < 1$ força $|z_2| = |f(z_1)| \ge 1$, contradizendo $|z_2| < 1$!

*Indução via contração de Asano*: Comece pelo produto desconexo dos fatores de aresta $\prod_{\{x, y\} \in E} (1 + A_{xy} u_{xy} + A_{xy} v_{xy} + u_{xy} v_{xy})$, que, pelo caso $N = 2$, nunca se anula quando todas as variáveis estão no disco unitário aberto $\mathbb{D}$. Contraia repetidamente duas variáveis $u, v$ pertencentes ao mesmo sítio da rede $x$ usando o **lema de Asano**: se um polinômio multiafim $Q(u, v) = \alpha + \beta u + \gamma v + \delta uv$ não tem zeros em $\mathbb{D} \times \mathbb{D}$, então o polinômio contraído $\tilde{Q}(w) = \alpha + \delta w$ não tem zero em $\mathbb{D}$! Demonstração do lema de Asano: suponha $\alpha + \delta w = 0$ com $|w| < 1$ ($\delta \neq 0$, logo $|\alpha/\delta| = |w| < 1$). Considere o quadrático $Q(\zeta, \zeta) = \delta\zeta^2 + (\beta + \gamma)\zeta + \alpha$. O produto de suas duas raízes $\zeta_1, \zeta_2$ satisfaz $|\zeta_1 \zeta_2| = |\alpha/\delta| = |w| < 1$, então ao menos uma raiz satisfaz $|\zeta_j| < 1$, dando $Q(\zeta_j, \zeta_j) = 0$ dentro de $\mathbb{D} \times \mathbb{D}$, contradição!

Contraindo todas as variáveis das extremidades das arestas em cada vértice $x$ em uma única variável $z_x$, obtém-se $P_\Lambda(z_1, \dots, z_N)$ sem zeros em $\mathbb{D}^N$. Pela simetria palindrômica $P_\Lambda(z) = z^N P_\Lambda(1/z)$, $P_\Lambda(z)$ também não tem zeros em $\{|z| > 1\}$, forçando toda raiz de $P_\Lambda(z)$ a estar sobre $|z| = 1$. Por fim, o teorema de Vitali transfere a ausência de zeros de $Z_\Lambda$ em $\{\operatorname{Re} h > 0\}$ para a holomorfia de $\psi(\beta, h) = \lim \frac{1}{|\Lambda|}\ln Z_\Lambda$.

## Exemplo resolvido

Calcule os zeros exatos de Lee-Yang de um par de Ising ferromagnético de dois spins com $\beta J = \frac{1}{2}\ln 2$ (de modo que $a = e^{-2\beta J} = 1/2$). O polinômio de Lee-Yang é
$$P(z) = 1 + 2a z + z^2 = z^2 + z + 1 = 0.$$
Suas raízes são as raízes cúbicas primitivas da unidade
$$z_{\pm} = \frac{-1 \pm i\sqrt{3}}{2} = e^{\pm 2\pi i/3},$$
que satisfazem $|z_{\pm}| = \sqrt{(-1/2)^2 + (\sqrt{3}/2)^2} = 1$ estritamente sobre a circunferência unitária! Observe o ângulo de fase exato $\theta = \arccos(-a) = \arccos(-1/2) = 2\pi/3$: quando $\beta J \to \infty$ ($a \to 0^+$), as raízes se movem em direção a $\pm i$; quando $\beta J \to 0^+$ ($a \to 1^-$), elas colidem em $z = -1$, permanecendo estritamente afastadas do eixo real positivo $z > 0$!

## Contraexemplo

Se a interação é **antiferromagnética** ($J < 0$), de modo que $a = e^{-2\beta J} > 1$, o teorema do círculo de Lee-Yang **falha** e os zeros deixam a circunferência unitária em direção ao **eixo real negativo**! Tome o antiferromagneto de dois spins com $a = e^{2\beta |J|} = 5/4$:
$$P(z) = z^2 + 2a z + 1 = z^2 + \frac{5}{2}z + 1 = (z + 2)\!\left(z + \frac{1}{2}\right) = 0.$$
Suas raízes são $z_1 = -2$ ($|z_1| = 2 \neq 1$) e $z_2 = -1/2$ ($|z_2| = 0,5 \neq 1$), situadas fora da circunferência unitária! Fisicamente, um antiferromagneto em $\mathbb{Z}^2$ PODE sofrer uma transição de fase em campo magnético real **não nulo** $h \neq 0$ (a curva crítica de Néel a paramagnético $h_c(T) > 0$), o que seria impossível se Lee-Yang valesse!

### Erro comum

Os estudantes às vezes concluem, a partir do teorema de Lee-Yang, que um modelo de Ising ferromagnético não tem NENHUMA transição de fase em qualquer ponto do plano $(\beta, h)$. De fato, quando $N \to \infty$ para $\beta > \beta_c$, os zeros complexos sobre a circunferência unitária $|z| = 1$ pinçam o eixo real positivo exatamente em $z = 1$ ($h = 0$), produzindo o salto exato de magnetização de primeira ordem através de $h = 0$! O teorema descarta transições de fase APENAS para $h \neq 0$.

## Conceitos relacionados

Esta aula baseia-se em Existência do limite termodinâmico para a energia livre e Funções analíticas. Ela conecta a mecânica estatística diretamente à análise complexa, à geometria das raízes de polinômios e às singularidades de borda de Yang-Lee.
