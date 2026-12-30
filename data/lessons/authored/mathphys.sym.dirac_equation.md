# Equação de Dirac, espinores e antipartículas

A equação de Klein-Gordon $(\Box + m^2)\phi = 0$ é de segunda ordem no tempo, o que permite que sua densidade de carga conservada assuma valores negativos e não consegue dar conta do spin-$1/2$ do elétron. Dirac fatorou o operador de onda relativístico em uma EDP matricial de primeira ordem $(i\gamma^\mu\partial_\mu - m)\psi = 0$ atuando sobre campos biespinoriais de quatro componentes $\psi \colon \mathbb{R}^{1,3} \to \mathbb{C}^4$. Essa única equação fornece simultaneamente uma densidade de probabilidade conservada estritamente positiva $\rho = \psi^{\dagger}\psi$, deduz o momento magnético exato do elétron $g = 2$ e força quatro soluções de onda plana em cada momento — dois estados de spin de energia positiva e dois estados de energia negativa reinterpretados como **antipartículas** de spin-$1/2$.

## Equação de Dirac covariante e corrente de probabilidade positiva

Em unidades naturais ($\hbar = c = 1$) com métrica $\eta = \operatorname{diag}(+1, -1, -1, -1)$ e matrizes gama satisfazendo $(\gamma^0)^{\dagger} = \gamma^0$, $(\gamma^i)^{\dagger} = -\gamma^i$ (equivalentemente $\gamma^0 (\gamma^\mu)^{\dagger} \gamma^0 = \gamma^\mu$), a **equação de Dirac** livre é $(i\gamma^\mu \partial_\mu - m)\psi = 0$. Definindo o **adjunto de Dirac** $\bar{\psi} = \psi^{\dagger}\gamma^0$ (necessário porque $\psi^{\dagger}\psi$ é a componente temporal de um quadrivetor, não um escalar de Lorentz!), a equação adjunta é $i(\partial_\mu\bar{\psi})\gamma^\mu + m\bar{\psi} = 0$. A **quadricorrente de Dirac** resultante $j^\mu = \bar{\psi}\gamma^\mu\psi$ satisfaz $\partial_\mu j^\mu = 0$ com densidade estritamente não negativa $j^0 = \psi^{\dagger}\psi \ge 0$.

## Autoespaços de onda plana e projetores de energia positiva/negativa

Substituindo $\psi(x) = u(p)e^{-ip\cdot x}$ obtém-se $(\not{p} - m)u(p) = 0$, enquanto $\psi(x) = v(p)e^{+ip\cdot x}$ fornece $(\not{p} + m)v(p) = 0$. Multiplicando por $\not{p} + m$ obtém-se $(p^2 - m^2)u(p) = 0$, impondo a relação de dispersão relativística $E(\mathbf{p}) = \pm\sqrt{|\mathbf{p}|^2 + m^2}$. Na forma do hamiltoniano de Dirac $i\partial_t\psi = H_D\psi$ com $H_D = -i\boldsymbol{\alpha}\cdot\nabla + m\beta$ ($\beta = \gamma^0$, $\alpha^i = \gamma^0\gamma^i$), a matriz $4 \times 4$ $H_D(\mathbf{p}) = \boldsymbol{\alpha}\cdot\mathbf{p} + m\beta$ satisfaz $H_D(\mathbf{p})^2 = (|\mathbf{p}|^2 + m^2)I_4$ e $\operatorname{Tr}(H_D(\mathbf{p})) = 0$, forçando dois autovalores $+E_{\mathbf{p}}$ (spin da partícula para cima/para baixo) e dois autovalores $-E_{\mathbf{p}}$ (spin da antipartícula para cima/para baixo).

## Somas de completeza de spin e decomposição em quiralidade

Usando a normalização covariante $\bar{u}_s(p)u_{s'}(p) = 2m\delta_{ss'}$ e $\bar{v}_s(p)v_{s'}(p) = -2m\delta_{ss'}$, as somas de polarização de spin resultam de forma limpa em $\sum_{s=1}^2 u_s(p)\bar{u}_s(p) = \not{p} + mI_4$ e $\sum_{s=1}^2 v_s(p)\bar{v}_s(p) = \not{p} - mI_4$. Além disso, os projetores quirais $P_{L, R} = \frac{1}{2}(I \mp \gamma_5)$ decompõem todo biespinor de Dirac em componentes de Weyl canhotas e destras $\psi = \psi_L + \psi_R$, que se desacoplam completamente no limite sem massa $m = 0$ e se acoplam exclusivamente através do termo de massa $m(\bar{\psi}_L\psi_R + \bar{\psi}_R\psi_L)$.

## Definição

No espaço-tempo de Minkowski $(\mathbb{R}^{1,3}, \eta)$ com $\eta = \operatorname{diag}(+1, -1, -1, -1)$ e unidades naturais $\hbar = c = 1$, a **equação de Dirac** livre para um campo espinorial de quatro componentes $\psi \colon \mathbb{R}^{1,3} \to \mathbb{C}^4$ de massa $m \ge 0$ é
$$(i\gamma^\mu \partial_\mu - m)\psi = 0.$$
Seu **adjunto de Dirac** é $\bar{\psi} = \psi^{\dagger}\gamma^0$ e sua **quadricorrente conservada** é $j^\mu = \bar{\psi}\gamma^\mu\psi$.

## Teorema

**Fatoração de Klein-Gordon, conservação da corrente e simetria espectral.** Seja $\psi \in C^2(\mathbb{R}^{1,3}; \mathbb{C}^4)$ solução de $(i\gamma^\mu\partial_\mu - m)\psi = 0$ com $\gamma^0(\gamma^\mu)^{\dagger}\gamma^0 = \gamma^\mu$. Então:
1. Cada componente de $\psi$ resolve a equação de Klein-Gordon $(\Box + m^2)\psi = 0$;
2. A corrente $j^\mu = \bar{\psi}\gamma^\mu\psi$ obedece $\partial_\mu j^\mu = 0$ com $j^0 = \psi^{\dagger}\psi \ge 0$;
3. Para todo $\mathbf{p} \in \mathbb{R}^3$, o hamiltoniano de Dirac no espaço de momentos $H_D(\mathbf{p}) = \boldsymbol{\alpha}\cdot\mathbf{p} + m\beta$ tem autovalores $+E_{\mathbf{p}}$ (multiplicidade 2) e $-E_{\mathbf{p}}$ (multiplicidade 2), onde $E_{\mathbf{p}} = \sqrt{|\mathbf{p}|^2 + m^2}$.

## Demonstração

Para (1), aplique o operador $(-i\gamma^\nu\partial_\nu - m)$ a $(i\gamma^\mu\partial_\mu - m)\psi = 0$:
$$0 = (-i\gamma^\nu\partial_\nu - m)(i\gamma^\mu\partial_\mu - m)\psi = (\gamma^\nu\gamma^\mu\partial_\nu\partial_\mu + m^2)\psi.$$
Como $\partial_\nu\partial_\mu$ é simétrico em $(\mu, \nu)$, substitua $\gamma^\nu\gamma^\mu$ por $\frac{1}{2}\{\gamma^\nu, \gamma^\mu\} = \eta^{\nu\mu}I_4$, obtendo $(\eta^{\mu\nu}\partial_\mu\partial_\nu + m^2)\psi = (\Box + m^2)\psi = 0$.

Para (2), tome o conjugado hermitiano de $i\gamma^\mu\partial_\mu\psi = m\psi$ para obter $-i(\partial_\mu\psi^{\dagger})(\gamma^\mu)^{\dagger} = m\psi^{\dagger}$. Multiplique à direita por $\gamma^0$ e use $(\gamma^\mu)^{\dagger}\gamma^0 = \gamma^0\gamma^\mu$:
$$-i(\partial_\mu\bar{\psi})\gamma^\mu = m\bar{\psi}.$$
Agora calcule o quadridivergente de $j^\mu = \bar{\psi}\gamma^\mu\psi$:
$$\partial_\mu(\bar{\psi}\gamma^\mu\psi) = (\partial_\mu\bar{\psi})\gamma^\mu\psi + \bar{\psi}\gamma^\mu(\partial_\mu\psi) = (im\bar{\psi})\psi + \bar{\psi}(-im\psi) = 0,$$
enquanto $j^0 = \psi^{\dagger}(\gamma^0)^2\psi = \psi^{\dagger}\psi \ge 0$.

Para (3), note que $\alpha^i = \gamma^0\gamma^i$ e $\beta = \gamma^0$ são hermitianas, sem traço e satisfazem $\{\alpha^i, \alpha^j\} = 2\delta^{ij}I_4$, $\{\alpha^i, \beta\} = 0$ e $\beta^2 = I_4$. Elevando $H_D(\mathbf{p})$ ao quadrado obtém-se
$$H_D(\mathbf{p})^2 = \sum_{i, j} \frac{1}{2}\{\alpha^i, \alpha^j\}p_i p_j + m\sum_i \{\alpha^i, \beta\}p_i + m^2\beta^2 = (|\mathbf{p}|^2 + m^2)I_4 = E_{\mathbf{p}}^2 I_4.$$
Assim, todo autovalor da matriz hermitiana $4 \times 4$ $H_D(\mathbf{p})$ é $+E_{\mathbf{p}}$ ou $-E_{\mathbf{p}}$. Como $\operatorname{Tr}(H_D(\mathbf{p})) = \sum p_i\operatorname{Tr}(\alpha^i) + m\operatorname{Tr}(\beta) = 0$, a soma dos quatro autovalores se anula, forçando multiplicidades exatas 2 para $+E_{\mathbf{p}}$ e 2 para $-E_{\mathbf{p}}$.

## Exemplo resolvido

Considere uma partícula de Dirac de massa $m = 3$ movendo-se com trimomento $\mathbf{p} = (0, 0, 4)$ (unidades naturais $\hbar = c = 1$). Sua energia relativística é $E = \sqrt{4^2 + 3^2} = 5$. Usando a identidade de completeza de spin $\sum_s u_s(p)\bar{u}_s(p) = \not{p} + mI_4$ e $\sum_{s'} u_{s'}(q)\bar{u}_{s'}(q) = \not{q} + mI_4$ para um segundo momento sobre a camada de massa $q = (5, 0, 0, -4)$ (espalhamento frontal, $p\cdot q = 25 - (-16) = 41$), calcule a amplitude quadrada somada sobre spins $\operatorname{Tr}\bigl((\not{p} + m)(\not{q} + m)\bigr)$:
$$\operatorname{Tr}\bigl((\not{p} + m)(\not{q} + m)\bigr) = \operatorname{Tr}(\not{p}\not{q}) + m\operatorname{Tr}(\not{p} + \not{q}) + m^2\operatorname{Tr}(I_4) = 4(p\cdot q) + 0 + 4m^2 = 4(41) + 4(9) = 200.$$
Observe que o traço depende apenas dos invariantes de Lorentz $p\cdot q$ e $m^2$.

## Contraexemplo

Se substituirmos o adjunto de Dirac $\bar{\psi} = \psi^{\dagger}\gamma^0$ pelo produto interno euclidiano ingênuo $\psi^{\dagger}\psi$ para construir um termo de massa "escalar de Lorentz" $m\psi^{\dagger}\psi$, a invariância de Lorentz se quebra! Sob um boost de Lorentz puro $S(\Lambda) = \exp(\frac{\eta}{2}\gamma^0\gamma^3)$, $S(\Lambda)$ é hermitiana (não unitária!), de modo que $S(\Lambda)^{\dagger} S(\Lambda) = \exp(\eta\gamma^0\gamma^3) \neq I_4$. Em contrapartida, $\gamma^0 S(\Lambda)^{\dagger} \gamma^0 = S(\Lambda)^{-1}$, provando que $\bar{\psi}\psi$ é invariante de Lorentz enquanto $\psi^{\dagger}\psi$ se transforma como a componente zero $j^0$ de um quadrivetor.

### Erro comum

Estudantes frequentemente interpretam a equação de Dirac apenas como uma equação de Schrödinger relativística de partícula única e tentam confinar uma partícula dentro de um degrau de potencial $V_0 > 2m$ conservando o número de partículas. Nesse regime o paradoxo de Klein mistura espinores de energia positiva e negativa (criação de pares), mostrando que uma teoria interagente consistente exige segunda quantização (eletrodinâmica quântica), na qual os modos de energia negativa se tornam operadores de criação de antipartículas.

## Conceitos relacionados

Esta aula se baseia em álgebras de Clifford e representações de matrizes gama e na equação de Schrödinger dependente do tempo. Ela fornece a base para as simetrias de paridade, conjugação de carga e reversão temporal.
