# Medida de Wiener e a fórmula de Feynman-Kac

Embora a integral de caminho de Feynman em tempo real $\int e^{iS[x]/\hbar}\mathcal{D}x$ não possua uma medida complexa enumeravelmente aditiva no espaço de caminhos, a rotação do tempo para o eixo imaginário (euclidiano) $t \mapsto -i\beta$ converte o grupo unitário oscilatório $e^{-itH}$ no semigrupo de contração do tipo calor $e^{-\beta H}$. Do lado euclidiano, o fator cinético $\exp(-\frac{1}{2}\int_0^\beta |\dot{\omega}(s)|^2\,ds)\,\mathcal{D}\omega$ é rigorosamente realizado como a **medida de Wiener** — a lei de probabilidade do movimento browniano. A fórmula de Feynman-Kac expressa todo o propagador euclidiano quântico $(e^{-\beta(-\frac{1}{2}\Delta + V)}\psi)(x)$ como uma esperança exata sobre caminhos brownianos ponderados pelo funcional de potencial $\exp(-\int_0^\beta V(\omega(s))\,ds)$.

## Medida de Wiener e o núcleo de calor livre

Para $H_0 = -\frac{1}{2}\Delta$ em $L^2(\mathbb{R}^d)$, o semigrupo $e^{-\beta H_0}$ ($\beta > 0$) tem núcleo integral igual à densidade de transição gaussiana do movimento browniano padrão $d$-dimensional:
$$p_\beta(x, y) = (2\pi\beta)^{-d/2}\exp\!\left(-\frac{|x - y|^2}{2\beta}\right).$$
O teorema de Wiener constrói uma única medida de probabilidade de Borel $\mathbb{P}_x$ no espaço de caminhos $C([0, \infty), \mathbb{R}^d)$ de trajetórias contínuas $\omega$ começando em $\omega(0) = x$ cujas distribuições finito-dimensionais em $0 < t_1 < \dots < t_n$ são os produtos $\prod_{j=1}^n p_{t_j - t_{j-1}}(x_{j-1}, x_j)$. Quase todo caminho browniano é contínuo, porém não diferenciável em nenhum ponto, com variação quadrática $\mathbb{E}_x[|\omega(t) - x|^2] = d\cdot t$.

## Representação por integral de caminho de Feynman-Kac

Adicionar um potencial real $V$ limitado inferiormente (por exemplo, contínuo e limitado inferiormente ou na classe de Kato) modifica o semigrupo de calor livre $e^{-\beta H_0}$ ponderando cada trajetória browniana $\omega$ começando em $x$ por $\exp(-\int_0^\beta V(\omega(s))\,ds)$:
$$\bigl(e^{-\beta(-\frac{1}{2}\Delta + V)}\psi\bigr)(x) = \mathbb{E}_x\!\left[\exp\!\left(-\int_0^\beta V(\omega(s))\,ds\right)\psi(\omega(\beta))\right].$$
Intuitivamente, caminhos que visitam regiões de potencial alto $V$ são exponencialmente suprimidos, enquanto caminhos que permanecem próximos de mínimos do potencial dominam a esperança quando $\beta \to \infty$.

## Melhoria de positividade, energia do estado fundamental e cotas diamagnéticas

Como o integrando $\exp(-\int_0^\beta V(\omega(s))\,ds)$ é estritamente positivo, o núcleo de $e^{-\beta H}$ é estritamente positivo em todo $\mathbb{R}^d \times \mathbb{R}^d$. Pelo teorema de Perron-Frobenius, isso implica imediatamente que, se $H$ tem um autovalor de estado fundamental $E_0 = \inf\sigma(H)$, então $E_0$ é **não degenerado** e sua autofunção de estado fundamental $\psi_0$ pode ser escolhida estritamente positiva ($\psi_0(x) > 0$ em todo lugar). Além disso, extrair a taxa de decaimento para $\beta$ grande recupera $E_0 = -\lim_{\beta \to \infty} \frac{1}{\beta}\ln \langle \psi, e^{-\beta H}\psi \rangle$ para qualquer função de teste não negativa $\psi \not\equiv 0$.

## Definição

Seja $\Omega_x = \{\omega \in C([0, \infty), \mathbb{R}^d) : \omega(0) = x\}$. A **medida de Wiener** $\mathbb{P}_x$ é a única medida de probabilidade em $\Omega_x$ sob a qual o processo coordenado $B_t(\omega) = \omega(t)$ tem incrementos gaussianos independentes $B_t - B_s \sim \mathcal{N}(0, (t-s)I_d)$ para $0 \le s < t$. O **semigrupo de Feynman-Kac** para $H = -\frac{1}{2}\Delta + V$ no tempo euclidiano $\beta > 0$ é
$$(T_\beta \psi)(x) = \mathbb{E}_x\!\left[\exp\!\left(-\int_0^\beta V(B_s)\,ds\right)\psi(B_\beta)\right].$$

## Teorema

**Fórmula de Feynman-Kac.** Seja $V \in C(\mathbb{R}^d, \mathbb{R})$ contínuo e limitado inferiormente ($V(x) \ge -M$); seja $H = -\frac{1}{2}\Delta + V$ o operador de Schrödinger autoadjunto em $L^2(\mathbb{R}^d)$. Então, para todo $\beta > 0$ e toda $\psi \in L^2(\mathbb{R}^d)$,
$$\bigl(e^{-\beta H}\psi\bigr)(x) = \mathbb{E}_x\!\left[\exp\!\left(-\int_0^\beta V(B_s)\,ds\right)\psi(B_\beta)\right] \qquad \text{para quase todo }x \in \mathbb{R}^d.$$

## Demonstração

Primeiro, verifique a fórmula para $V \in C_b(\mathbb{R}^d)$ contínuo e limitado usando a fórmula do produto de Trotter. Como $H_0 = -\frac{1}{2}\Delta \ge 0$ e $V$ é limitado, $H = H_0 + V$ é autoadjunto em $\mathcal{D}(H_0)$ e o teorema de Trotter fornece convergência forte:
$$e^{-\beta(H_0 + V)}\psi = \lim_{n \to \infty} \bigl(e^{-(\beta/n)H_0} e^{-(\beta/n)V}\bigr)^n \psi \qquad \text{em }L^2(\mathbb{R}^d).$$
Escreva a composição $n$-vezes usando o núcleo gaussiano livre $p_{\beta/n}(x, y)$:
$$\Bigl(\bigl(e^{-(\beta/n)H_0} e^{-(\beta/n)V}\bigr)^n \psi\Bigr)(x) = \int_{\mathbb{R}^{dn}} \prod_{j=1}^n p_{\beta/n}(x_{j-1}, x_j)\,\exp\!\left(-\frac{\beta}{n}\sum_{j=1}^n V(x_j)\right)\psi(x_n)\,dx_1\cdots dx_n$$
com $x_0 = x$. Pela propriedade das distribuições finito-dimensionais da medida de Wiener $\mathbb{P}_x$, essa integral $n$-vezes é igual à esperança no espaço de caminhos
$$\mathbb{E}_x\!\left[\exp\!\left(-\frac{\beta}{n}\sum_{j=1}^n V(B_{j\beta/n})\right)\psi(B_\beta)\right].$$
Para todo caminho browniano contínuo $s \mapsto B_s$, a soma de Riemann $\frac{\beta}{n}\sum_{j=1}^n V(B_{j\beta/n})$ converge pontualmente para $\int_0^\beta V(B_s)\,ds$ quando $n \to \infty$, permanecendo uniformemente limitada por $\beta\|V\|_\infty$. Pelo teorema da convergência dominada, a esperança converge para $\mathbb{E}_x[\exp(-\int_0^\beta V(B_s)\,ds)\psi(B_\beta)]$. Como a convergência forte em $L^2$ implica convergência quase certa ao longo de uma subsequência, os dois lados coincidem quase certamente. Por fim, para $V$ limitado inferiormente ($V \ge -M$), aproxime por potenciais truncados $V_R = \min(V, R)$ e passe ao limite monótono $R \to \infty$ usando convergência monótona na esperança e convergência monótona de formas para $H_R \to H$.

## Exemplo resolvido

Considere o potencial constante deslocado $V(x) = V_0$ em $\mathbb{R}$ e um potencial linear $V(x) = g x$ em $\mathbb{R}$ (para $g > 0$, sobre uma função de teste $\psi(x) \equiv 1$ em tempo euclidiano finito $\beta$). Para $V(x) = gx$, a integral de caminho $\int_0^\beta g B_s\,ds$ com $B_0 = x$ é uma variável aleatória gaussiana:
$$Y = \int_0^\beta g B_s\,ds = g\beta x + g\int_0^\beta (B_s - x)\,ds.$$
Sua média é $\mu = g\beta x$ e sua variância é calculada usando $\operatorname{Cov}(B_s - x, B_u - x) = \min(s, u)$:
$$\operatorname{Var}(Y) = g^2 \int_0^\beta \int_0^\beta \min(s, u)\,ds\,du = g^2 \cdot 2\int_0^\beta \left(\int_0^u s\,ds\right)du = g^2 \int_0^\beta u^2\,du = \frac{g^2 \beta^3}{3}.$$
Calcular a função geradora de momentos $\mathbb{E}[e^{-Y}] = e^{-\mu + \frac{1}{2}\operatorname{Var}(Y)}$ fornece a evolução exata de Feynman-Kac
$$\bigl(e^{-\beta H} \mathbf{1}\bigr)(x) = \exp\!\left(-g\beta x + \frac{g^2 \beta^3}{6}\right).$$
Para $g = 3$, $\beta = 2$ e $x = 1$, o expoente é $-3(2)(1) + \frac{9(8)}{6} = -6 + 12 = 6$, resultando em $e^6$.

## Contraexemplo

Se $V(x)$ é ilimitado inferiormente de forma demasiado violenta — por exemplo, $V(x) = -x^4$ em $\mathbb{R}$ — a esperança de Feynman-Kac $\mathbb{E}_x[\exp(\int_0^\beta B_s^4\,ds)]$ diverge para $+\infty$ para todo $\beta > 0$, pois as caudas brownianas $\mathbb{P}_x(\sup_{s\le\beta}|B_s| > R) \sim e^{-R^2/(2\beta)}$ não conseguem suprimir $e^{+\beta R^4}$. Correspondentemente, $H = -\frac{1}{2}\frac{d^2}{dx^2} - x^4$ deixa de ser essencialmente autoadjunto em $C_c^{\infty}(\mathbb{R})$ (ele tem índices de deficiência $(2, 2)$ porque partículas clássicas atingem o infinito em tempo finito!).

### Erro comum

Os estudantes frequentemente pensam que a medida de Wiener se concentra em caminhos suaves (diferenciáveis) onde a ação formal $\int_0^\beta \frac{1}{2}\dot{\omega}(s)^2\,ds$ é finita. Na realidade, o conjunto de caminhos diferenciáveis em pelo menos um único ponto tem medida de Wiener **nula**; o termo cinético $\exp(-\frac{1}{2}\int \dot{\omega}^2\,ds)$ é inteiramente absorvido na medida gaussiana de cilindros $\mathbb{P}_x$ e não pode ser separado de $\mathcal{D}\omega$.

## Conceitos relacionados

Esta aula se baseia no teorema de Stone e em grupos unitários fortemente contínuos e no movimento browniano. Ela fornece a base para a fórmula do produto de Trotter e as integrais de caminho de Feynman.
