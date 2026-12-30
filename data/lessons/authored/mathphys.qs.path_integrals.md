# Fórmula do produto de Trotter e integrais de caminho de Feynman

Quando um hamiltoniano se decompõe em partes cinética e potencial que não comutam $H = T + V$, a exponencial não se fatora: $e^{-it(T+V)} \neq e^{-itT}e^{-itV}$. No entanto, ao longo de uma fatia de tempo infinitesimal $\Delta t = t/n$, o erro de Baker-Campbell-Hausdorff é $O((\Delta t)^2)$, de modo que repetir $n$ fatias alternadas acumula apenas $O(n(\Delta t)^2) = O(t^2/n) \to 0$. A fórmula do produto de Trotter torna essa decomposição rigorosa para operadores autoadjuntos ilimitados e, quando escrita como uma integral de posição $n$-upla, produz diretamente a integral de caminho de Feynman fatiada no tempo, ponderada pela ação clássica $e^{iS/\hbar}$.

## Decomposição de operadores e o teorema de Lie-Trotter

Para matrizes de dimensão finita $A$ e $B$, Sophus Lie provou que $\lim_{n \to \infty}(e^{A/n}e^{B/n})^n = e^{A+B}$, pois $e^{A/n}e^{B/n} = e^{(A+B)/n + \frac{1}{2n^2}[A, B] + O(n^{-3})}$. Hale Trotter (1959) estendeu esse resultado a operadores autoadjuntos ilimitados: se $A$ e $B$ são autoadjuntos e $A + B$ é essencialmente autoadjunto em $\mathcal{D}(A) \cap \mathcal{D}(B)$, então $(e^{-itA/n}e^{-itB/n})^n \to e^{-it\overline{(A+B)}}$ fortemente para todo $t \in \mathbb{R}$; de modo análogo, para semigrupos de contração $(e^{-\beta A/n}e^{-\beta B/n})^n \to e^{-\beta(A+B)}$ quando $A, B \ge 0$. A decomposição simétrica de Strang $e^{-i\Delta t B/2}e^{-i\Delta t A}e^{-i\Delta t B/2}$ cancela o erro de comutador $O((\Delta t)^2)$, melhorando o erro global de $O(t^2/n)$ para $O(t^3/n^2)$.

## Do fatiamento temporal ao funcional de ação de Feynman

Aplique a fórmula de Trotter a $H = H_0 + V$ em $L^2(\mathbb{R})$ com $H_0 = -\frac{\hbar^2}{2m}\frac{d^2}{dx^2}$ e fatia $\Delta t = t/n$. O núcleo do propagador livre é $K_0(x, y; \Delta t) = \sqrt{\frac{m}{2\pi i\hbar\Delta t}}\exp\!\left(\frac{im(x-y)^2}{2\hbar\Delta t}\right)$. Inserindo $n-1$ resoluções da identidade em $(e^{-i\Delta t H_0/\hbar}e^{-i\Delta t V/\hbar})^n\psi(x_n)$, obtém-se
$$\psi_n(x_n, t) = \left(\frac{m}{2\pi i\hbar\Delta t}\right)^{n/2}\int_{\mathbb{R}^n} \exp\!\left(\frac{i}{\hbar}\sum_{j=1}^{n}\Delta t\left[\frac{m}{2}\left(\frac{x_j - x_{j-1}}{\Delta t}\right)^2 - V(x_{j-1})\right]\right)\psi(x_0)\,dx_0\cdots dx_{n-1}.$$
A soma de Riemann no expoente é precisamente a ação clássica discretizada $S_n = \sum_{j=1}^n \Delta t\,L(x_j, \dot{x}_j)$, convergindo formalmente para $S[x] = \int_0^t \left(\frac{1}{2}m\dot{x}^2 - V(x)\right)ds$.

## Fase estacionária e o limite clássico hbar -> 0

Diferentemente da integral de Wiener euclidiana, o teorema de Cameron (1960) prova que **não existe medida complexa enumeravelmente aditiva** no espaço de caminhos que reproduza o núcleo de Feynman em tempo real. Em vez disso, o limite fatiado no tempo deve ser interpretado por meio de produtos de Trotter, continuação analítica a partir do tempo euclidiano ou integrais oscilatórias de Fresnel. Quando $\hbar \to 0$, as oscilações rápidas de $e^{iS[x]/\hbar}$ cancelam-se destrutivamente, exceto próximo de caminhos em que a primeira variação $\delta S[x] = 0$, recuperando as equações de Euler-Lagrange da mecânica clássica.

## Definição

Sejam $A$ e $B$ operadores autoadjuntos em $\mathcal{H}$ tais que $A + B$ é essencialmente autoadjunto em $\mathcal{D}(A) \cap \mathcal{D}(B)$, com fecho $C = \overline{A + B}$. O **produto de Lie-Trotter com $n$ fatias** no tempo $t \in \mathbb{R}$ é $U_n(t) = (e^{-itA/n}e^{-itB/n})^n$. Para uma partícula unidimensional de massa $m$ em potencial $V$, a **ação clássica fatiada no tempo** ao longo dos pontos $(x_0, x_1, \dots, x_n)$ com passo $\Delta t = t/n$ é
$$S_n(x_0, \dots, x_n) = \sum_{j=1}^{n} \Delta t\left[\frac{m}{2}\left(\frac{x_j - x_{j-1}}{\Delta t}\right)^2 - V(x_{j-1})\right].$$

## Teorema

**Fórmula do produto de Trotter.** Sejam $A$ e $B$ operadores autoadjuntos em $\mathcal{H}$ tais que $A + B$ é essencialmente autoadjunto em $\mathcal{D}(A) \cap \mathcal{D}(B)$, e seja $C = \overline{A + B}$. Então, para todo $\psi \in \mathcal{H}$ e todo $t \in \mathbb{R}$,
$$\lim_{n \to \infty} \bigl(e^{-itA/n}e^{-itB/n}\bigr)^n \psi = e^{-itC}\psi \qquad \text{em }\mathcal{H}.$$

## Demonstração

Escreva $V(s) = e^{-isA}e^{-isB}$ e $U(s) = e^{-isC}$ para $s \in \mathbb{R}$; ambos são operadores unitários. Para qualquer $\psi \in \mathcal{H}$, telescopando a diferença $V(t/n)^n\psi - U(t/n)^n\psi$, obtém-se
$$V(t/n)^n\psi - U(t/n)^n\psi = \sum_{k=0}^{n-1} V(t/n)^k \bigl(V(t/n) - U(t/n)\bigr) U(t/n)^{n-1-k}\psi.$$
Tomando normas e usando a unitariedade de $V(t/n)$, resulta
$$\bigl\|V(t/n)^n\psi - U(t)\psi\bigr\| \le n \sup_{0 \le r \le t} \left\|\frac{V(t/n) - U(t/n)}{t/n} U(r)\psi\right\| \cdot \frac{|t|}{n} = |t| \sup_{0 \le r \le t} \left\|\frac{V(s) - U(s)}{s} U(r)\psi\right\|_{s = t/n}.$$
Verifique agora a derivada forte em $s = 0$ sobre $\mathcal{D}_0 = \mathcal{D}(A) \cap \mathcal{D}(B)$. Para qualquer $\phi \in \mathcal{D}_0$,
$$\frac{V(s)\phi - \phi}{s} = e^{-isA}\frac{e^{-isB}\phi - \phi}{s} + \frac{e^{-isA}\phi - \phi}{s} \xrightarrow{s \to 0} -iB\phi - iA\phi = -iC\phi = \lim_{s \to 0}\frac{U(s)\phi - \phi}{s}.$$
Logo, $\lim_{s \to 0} \frac{V(s) - U(s)}{s}\phi = 0$ para todo $\phi \in \mathcal{D}_0$. Como $\mathcal{D}_0$ é um núcleo essencial para $C$, a resolvente $(C + iI)^{-1}$ aplica o subespaço denso $(C + iI)\mathcal{D}_0$ sobre $\mathcal{D}_0$. Aplicando o princípio da limitação uniforme (via lema de Chernoff sobre a família $s^{-1}(V(s) - I)$ contra $(C + iI)^{-1}$), estende-se $\lim_{s \to 0} \|s^{-1}(V(s) - U(s))U(r)\psi\| = 0$ uniformemente sobre $r$ em compactos de $[0, t]$ para todo $\psi$ no conjunto denso $\mathcal{D}(C)$ (e, pela unitariedade de $V(t/n)^n$ e $U(t)$, para todo $\psi \in \mathcal{H}$).

## Exemplo resolvido

Considere uma partícula livre de massa $m = 2$ movendo-se de $x_0 = 0$ até $x_2 = 6$ em tempo total $t = 2$ com $n = 2$ fatias ($\Delta t = 1$) ao longo de um caminho linear por partes passando por $x_1 = 2$ em um potencial constante $V(x) = 3$. As velocidades fatiadas são $v_1 = (2 - 0)/1 = 2$ e $v_2 = (6 - 2)/1 = 4$. A ação clássica fatiada no tempo é
$$S_2 = \Delta t\left(\frac{1}{2}m v_1^2 - V\right) + \Delta t\left(\frac{1}{2}m v_2^2 - V\right) = 1\cdot(4 - 3) + 1\cdot(16 - 3) = 1 + 13 = 14.$$
Compare com o caminho clássico estacionário $x_{\mathrm{cl}}(s) = 3s$ passando por $x_1 = 3$ ($v_1 = v_2 = 3$): sua ação é $S_{\mathrm{cl}} = 1\cdot(9 - 3) + 1\cdot(9 - 3) = 12 < 14$, ilustrando o princípio da mínima ação de Hamilton. Para as matrizes de Pauli $2 \times 2$, $A = \sigma_x$ e $B = \sigma_z$, a norma do comutador é $\|[A, B]\| = \|2i\sigma_y\| = 2$, controlando o erro de decomposição de Trotter $O(t^2/n)$.

## Contraexemplo

A autoadjunção essencial de $A + B$ em $\mathcal{D}(A) \cap \mathcal{D}(B)$ é indispensável. Se $A$ e $B$ são autoadjuntos, mas $\mathcal{D}(A) \cap \mathcal{D}(B) = \{0\}$, então $A + B$ nem sequer está densamente definido. De modo mais sutil, tome dois operadores autoadjuntos $A, B \ge 0$ cuja soma algébrica em $\mathcal{D}(A) \cap \mathcal{D}(B)$ é simétrica, mas tem índices de deficiência não nulos (não é essencialmente autoadjunta): então $(e^{-\beta A/n}e^{-\beta B/n})^n$ ainda converge para a **soma de forma** $e^{-\beta(A \dot{+} B)}$ (teorema de Kato), enquanto o produto de Trotter unitário $(e^{-itA/n}e^{-itB/n})^n$ pode deixar de convergir para uma extensão escolhida do operador ou deixar de distinguir entre extensões autoadjuntas não equivalentes!

### Erro comum

Estudantes frequentemente afirmam que a integral de caminho de Feynman é definida por uma medida de probabilidade complexa $\mu_F$ em $C([0, t], \mathbb{R})$ análoga à medida de Wiener. O teorema de Cameron prova que não existe medida complexa enumeravelmente aditiva de variação total finita para $\exp(\frac{im}{2\hbar}\int \dot{x}^2\,ds)\mathcal{D}x$, pois a densidade de Fresnel $(2\pi i\Delta t)^{-1/2}$ tem norma $L^1$ total $\infty$ (e mesmo para variância complexa regularizada gaussiana $\sigma^2 = \epsilon + i$, a variação total com $n$ fatias diverge como $(1 + \epsilon^{-2})^{n/4} \to \infty$).

## Conceitos relacionados

Esta lição baseia-se na medida de Wiener e na fórmula de Feynman-Kac. Ela faz a ponte entre a mecânica quântica e a teoria quântica de campos euclidiana e os algoritmos de simulação hamiltoniana.
