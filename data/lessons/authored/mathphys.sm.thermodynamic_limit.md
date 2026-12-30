# Existência do limite termodinâmico para a energia livre

A termodinâmica macroscópica trata a energia livre como uma grandeza extensiva: dobrar o volume de um cristal dobra sua energia livre de Helmholtz, independentemente da forma do recipiente ou dos spins fixados em suas paredes. Para uma caixa de rede finita $\Lambda \Subset \mathbb{Z}^d$, no entanto, os termos de fronteira perturbam a densidade de energia livre em volume finito $f_\Lambda^\eta = -\frac{1}{\beta|\Lambda|}\ln Z_\Lambda^\eta$. Provar a **existência do limite termodinâmico** estabelece que, à medida que $\Lambda$ cresce no sentido de van Hove (de modo que sua razão superfície-volume $|\partial\Lambda|/|\Lambda| \to 0$), $f_\Lambda^\eta$ converge para um único limite convexo e independente da fronteira $f(\beta, h)$ — garantindo calor específico e compressibilidade isotérmica bem definidos.

## Controle superfície-volume e convergência de van Hove

Para uma caixa finita $\Lambda \Subset \mathbb{Z}^d$, defina sua **fronteira** $\partial\Lambda = \{x \in \Lambda : \exists\,y \in \Lambda^c,\; \|x - y\|_1 = 1\}$. Uma sequência de volumes finitos $\Lambda_n \Subset \mathbb{Z}^d$ converge para $\mathbb{Z}^d$ **no sentido de van Hove** se $|\Lambda_n| \to \infty$ e $|\partial\Lambda_n|/|\Lambda_n| \to 0$. Para um cubo $d$-dimensional $B_L = \{1, \dots, L\}^d$, o volume é $L^d$ enquanto o tamanho da fronteira é $O(2d L^{d-1})$, logo $|\partial B_L|/|B_L| \le 2d/L \to 0$. Como cada sítio em $\partial\Lambda$ tem no máximo $2d$ vizinhos fora de $\Lambda$, trocar a condição de fronteira $\eta$ por $\eta'$ desloca o hamiltoniano de Ising de vizinhos mais próximos em no máximo $|H_\Lambda^\eta(\sigma) - H_\Lambda^{\eta'}(\sigma)| \le 2d|J|\,|\partial\Lambda|$.

## Subaditividade ao longo de cubos e lema de Fekete

Para provar a convergência da **pressão** $\psi_\Lambda = \frac{1}{|\Lambda|}\ln Z_\Lambda^{\mathrm{free}}$ (relacionada à densidade de energia livre por $f_\Lambda = -\beta^{-1}\psi_\Lambda$), ladrilhe um cubo grande $B_{mL}$ com $m^d$ translações disjuntas de $B_L$. Remover as ligações de interação que cruzam as interfaces internas entre sub-cubos altera o hamiltoniano em no máximo $O(m^d \cdot d L^{d-1})$, desacoplando $Z_{B_{mL}}$ em $(Z_{B_L})^{m^d}$ a menos de um fator de superfície $\exp(O(m^d L^{d-1}))$. Tomando logaritmos e dividindo por $(mL)^d$ obtém-se superaditividade aproximada (ou subaditividade exata após deslocar por um termo de superfície), forçando a convergência pelo lema de Fekete.

## Convexidade, independência da fronteira e estabilidade termodinâmica

Como $Z_\Lambda^\eta$ satisfaz $e^{-\beta \Delta H_{\max}} Z_\Lambda^{\eta'} \le Z_\Lambda^\eta \le e^{+\beta \Delta H_{\max}} Z_\Lambda^{\eta'}$, a diferença $|f_\Lambda^\eta - f_\Lambda^{\eta'}| \le 2d|J|\frac{|\partial\Lambda|}{|\Lambda|} \to 0$ se anula no limite de van Hove: **toda** condição de fronteira produz exatamente a mesma densidade de energia livre limite $f(\beta, h)$! Além disso, a desigualdade de Hölder prova que $\psi_\Lambda(\beta, h)$ é convexa em $(\beta, h)$, de modo que seu limite pontual $\psi(\beta, h)$ é convexo (portanto contínuo e diferenciável quase em toda parte) — garantindo calor específico e suscetibilidade não negativos em todos os pontos onde existem.

## Definição

Seja $\Lambda \Subset \mathbb{Z}^d$ finito com função de partição de Ising de vizinhos mais próximos $Z_\Lambda^\eta(\beta, h)$. A **pressão em volume finito** e a **densidade de energia livre** são
$$\psi_\Lambda^{\eta}(\beta, h) = \frac{1}{|\Lambda|}\ln Z_\Lambda^{\eta}(\beta, h), \qquad f_\Lambda^{\eta}(\beta, h) = -\frac{1}{\beta}\psi_\Lambda^{\eta}(\beta, h).$$
Uma sequência $\{\Lambda_n\}$ converge no **sentido de van Hove** se $|\Lambda_n| \to \infty$ e $|\partial\Lambda_n|/|\Lambda_n| \to 0$.

## Teorema

**Existência e Independência da Fronteira do Limite Termodinâmico.** Para o modelo de Ising de vizinhos mais próximos em $\mathbb{Z}^d$ com acoplamento $J \in \mathbb{R}$, campo $h \in \mathbb{R}$ e $\beta > 0$:
1. O limite $\psi(\beta, h) = \lim_{L \to \infty} \psi_{B_L}^{\mathrm{free}}(\beta, h)$ existe e é finito, convexo em $(\beta, h)$ e contínuo.
2. Para qualquer sequência de van Hove $\Lambda_n$ e qualquer sequência de condições de fronteira $\eta_n \in \Omega$, $\lim_{n \to \infty} \psi_{\Lambda_n}^{\eta_n}(\beta, h) = \psi(\beta, h)$.

## Demonstração

Primeiro estabeleça a independência da fronteira em qualquer $\Lambda$ finito. Entre duas condições de fronteira $\eta$ e $\eta'$, a diferença de acoplamento na fronteira satisfaz $|H_\Lambda^{\eta}(\sigma) - H_\Lambda^{\eta'}(\sigma)| \le 2|J|\,|\partial_{\mathrm{edge}}\Lambda| \le 4d|J|\,|\partial\Lambda|$, onde $\partial_{\mathrm{edge}}\Lambda$ conta as arestas entre $\Lambda$ e $\Lambda^c$. Somando $e^{-\beta H_\Lambda^\eta}$ sobre $\sigma \in \Omega_\Lambda$ obtém-se
$$e^{-4\beta d|J|\,|\partial\Lambda|} Z_\Lambda^{\eta'} \le Z_\Lambda^{\eta} \le e^{+4\beta d|J|\,|\partial\Lambda|} Z_\Lambda^{\eta'}.$$
Tomando $\frac{1}{|\Lambda|}\ln$ obtém-se $|\psi_\Lambda^{\eta} - \psi_\Lambda^{\eta'}| \le 4\beta d|J|\frac{|\partial\Lambda|}{|\Lambda|} \to 0$ ao longo de qualquer sequência de van Hove.

Em seguida, prove a convergência de $\psi_{B_L}^{\mathrm{free}}$ para cubos $B_L = \{1, \dots, L\}^d$. Fixe $L$ e seja $N \gg L$; escreva $N = qL + r$ com $0 \le r < L$. Empacote $q^d$ translações disjuntas $B_L^{(1)}, \dots, B_L^{(q^d)}$ dentro de $B_N$, deixando um conjunto restante $R$ de tamanho $|R| = N^d - (qL)^d \le d L N^{d-1}$. O número de arestas conectando sub-cubos distintos ou tocando $R$ é limitado por $E_{\mathrm{cut}} \le d q^d L^{d-1} + 2d|R|$. Remover essas arestas de $H_{B_N}^{\mathrm{free}}$ desacopla $Z_{B_N}^{\mathrm{free}}$ em $(Z_{B_L}^{\mathrm{free}})^{q^d} \cdot 2^{|R|}$ (a menos de $\pm \beta|h|\,|R|$ proveniente do campo magnético em $R$), resultando em
$$\ln Z_{B_N}^{\mathrm{free}} \ge q^d \ln Z_{B_L}^{\mathrm{free}} - \beta|J|\,E_{\mathrm{cut}} - \beta|h|\,|R|.$$
Dividindo por $N^d$ e tomando $N \to \infty$ (onde $(qL)^d/N^d \to 1$, $|R|/N^d \to 0$ e $E_{\mathrm{cut}}/N^d \to d/L$) obtém-se
$$\liminf_{N \to \infty} \psi_{B_N}^{\mathrm{free}} \ge \psi_{B_L}^{\mathrm{free}} - \frac{\beta d|J|}{L}.$$
Tomando $\limsup_{L \to \infty}$ no lado direito obtém-se $\liminf_{N \to \infty} \psi_{B_N}^{\mathrm{free}} \ge \limsup_{L \to \infty} \psi_{B_L}^{\mathrm{free}}$, provando que o limite $\psi(\beta, h)$ existe! A convexidade segue da desigualdade de Hölder aplicada a $Z_\Lambda(\lambda x_1 + (1-\lambda)x_2) \le Z_\Lambda(x_1)^\lambda Z_\Lambda(x_2)^{1-\lambda}$ no vetor de parâmetros $x = (\beta J, \beta h)$; a extensão para $\Lambda_n$ de van Hove arbitrário usa a mesma cota de ladrilhamento com cubos $B_L$ cobrindo o interior de $\Lambda_n$.

## Exemplo resolvido

Considere uma caixa quadrada $d = 2$, $B_L = \{1, \dots, L\}^2$ com $L = 20$, $J = 1$ e $\beta = 0.5$. A caixa tem $|B_L| = 20^2 = 400$ sítios e contagem exata de arestas de fronteira $|\partial_{\mathrm{edge}} B_L| = 4L = 80$ arestas saindo de $B_L$ para $B_L^c$. Trocar de todas-mais ($\eta \equiv +1$) para condições de fronteira livres altera o hamiltoniano em no máximo $|J|\,|\partial_{\mathrm{edge}} B_L| = 80$, de modo que a diferença de pressão é rigorosamente limitada por
$$\bigl|\psi_{B_{20}}^{+} - \psi_{B_{20}}^{\mathrm{free}}\bigr| \le \frac{\beta |J|\cdot 4L}{L^2} = \frac{0.5 \cdot 80}{400} = 0.10.$$
Dobrar o lado da caixa para $L = 200$ reduz essa cota rigorosa de erro de fronteira dez vezes, para 0,01, e à medida que $L \to \infty$ o erro se anula como $O(1/L)$.

## Contraexemplo

A **condição de van Hove** $|\partial\Lambda_n|/|\Lambda_n| \to 0$ é crucial — e falha em grafos não amenáveis, como a **árvore de Cayley (rede de Bethe)** de grau $z \ge 3$! Em uma árvore de Cayley binária ($z = 3$) de profundidade $n$, o número de sítios é $|\Lambda_n| = 1 + 3(2^n - 1) \sim 3\cdot 2^n$, enquanto o número de folhas na fronteira é $|\partial\Lambda_n| = 3\cdot 2^{n-1}$. Assim, a razão superfície-volume permanece estritamente limitada longe de zero: $|\partial\Lambda_n|/|\Lambda_n| \to 1/2 \neq 0$! Consequentemente, na rede de Bethe, condições de fronteira livres e condições de fronteira todas-mais produzem energias livres por sítio limite **estritamente diferentes**! Do mesmo modo, interações de longo alcance que decaem mais lentamente que $r^{-d}$ (como a gravidade $1/r$ não blindada em 3D) violam a extensividade ($H \sim N^{5/3}$), de modo que $f_\Lambda$ diverge quando $|\Lambda| \to \infty$.

### Erro comum

Os estudantes às vezes confundem **independência da fronteira da densidade de energia livre** $f(\beta, h)$ com **unicidade do estado de Gibbs** $\mu$. A baixa temperatura ($T < T_c, h = 0$) em 2D, as energias livres com fronteira mais e com fronteira menos convergem para exatamente o mesmo limite $f(\beta, 0)$, ainda que seus estados de Gibbs $\mu^+ \neq \mu^-$ tenham magnetizações opostas $\pm m^*$: a transição de fase aparece como uma *quina* (descontinuidade em $\partial f/\partial h$) em $h = 0$, e não como um salto em $f$!

## Conceitos relacionados

Esta aula baseia-se em Modelos de spin em rede e medidas de Gibbs em volume finito e Função de partição canônica e energia livre. Ela fornece a base para o teorema do círculo de Lee-Yang e a analiticidade da energia livre.
