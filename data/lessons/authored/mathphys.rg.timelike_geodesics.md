# Geodésicas no espaço-tempo, tempo próprio e desvio geodésico

Na relatividade geral, a gravidade não é uma força que empurra as partículas para fora de trajetórias retas: corpos massivos em queda livre e fótons se movem ao longo de **geodésicas** da métrica curva do espaço-tempo $g_{\mu\nu}$, determinadas pela conexão de Levi-Civita $\Gamma^\mu_{\alpha\beta}$. Por causa da desigualdade triangular reversa na assinatura lorentziana, as geodésicas tipo tempo **maximizam** localmente (em vez de minimizar!) o tempo próprio decorrido $\tau = \int \sqrt{-g_{\mu\nu}\dot{x}^\mu \dot{x}^\nu}\,d\lambda$. Enquanto um único observador em queda livre sente força gravitacional nula (o princípio da equivalência), a aceleração relativa entre DOIS observadores vizinhos em queda livre obedece à **equação do desvio geodésico**, medindo diretamente o tensor de curvatura de Riemann como forças de maré físicas.

## Tempo próprio variacional e a equação da geodésica

Para uma linha de mundo tipo tempo $\gamma(\lambda)$ em $(M, g)$ com assinatura $(-, +, +, +)$ e $c = 1$, o tempo próprio decorrido é $\tau[\gamma] = \int_a^b \sqrt{-g_{\mu\nu}(\gamma)\dot{\gamma}^\mu \dot{\gamma}^\nu}\,d\lambda$. Aplicando a estacionariedade de Euler-Lagrange $\delta\tau = 0$ e reparametrizando pelo tempo próprio $\tau$ (de modo que $g_{\mu\nu}\dot{x}^\mu\dot{x}^\nu = -1$), obtém-se a **equação da geodésica**:
$$\frac{d^2 x^\mu}{d\tau^2} + \Gamma^\mu_{\alpha\beta}\frac{dx^\alpha}{d\tau}\frac{dx^\beta}{d\tau} = 0, \qquad \Gamma^\mu_{\alpha\beta} = \frac{1}{2}g^{\mu\rho}\bigl(\partial_\alpha g_{\beta\rho} + \partial_\beta g_{\alpha\rho} - \partial_\rho g_{\alpha\beta}\bigr).$$
Equivalentemente, $\nabla_{\dot{\gamma}}\dot{\gamma} = 0$, o que significa que a quadrivelocidade tangente $u^\mu = dx^\mu/d\tau$ é transportada paralelamente ao longo de si mesma. Ao longo de qualquer geodésica parametrizada afim, $g(\dot{\gamma}, \dot{\gamma})$ é estritamente constante, preservando globalmente o caráter causal (tipo tempo, tipo luz ou tipo espaço).

## Campos vetoriais de Killing e momentos geodésicos conservados

Sempre que um espaço-tempo admite uma simetria contínua gerada por um **campo vetorial de Killing** $K^\mu$ satisfazendo $\mathcal{L}_K g = 0$ (equivalentemente, a equação de Killing $\nabla_\mu K_\nu + \nabla_\nu K_\mu = 0$), o produto interno $Q = g_{\mu\nu} K^\mu \dot{\gamma}^\nu = K_\mu u^\mu$ é **estritamente constante** ao longo de toda geodésica! Em coordenadas nas quais as componentes da métrica $g_{\mu\nu}$ são independentes de uma coordenada $x^\alpha$, $\partial_\alpha$ é imediatamente um vetor de Killing e o momento covariante $p_\alpha = g_{\alpha\beta}\dot{x}^\beta$ é conservado (energia $E = -p_t$ pela estacionariedade, momento angular $L = p_\phi$ pela simetria axial).

## Desvio geodésico e aceleração de maré física

Considere uma família suave a um parâmetro de geodésicas $\gamma(s, \tau)$ com quadrivelocidade $u^\mu = \partial_\tau x^\mu$ e vetor de separação (de Jacobi) $\xi^\mu = \partial_s x^\mu$ conectando partículas de teste vizinhas em queda livre. Derivando duas vezes ao longo de $u$, obtém-se a **equação do desvio geodésico**:
$$\frac{D^2 \xi^\mu}{d\tau^2} = -R^\mu{}_{\nu\rho\sigma}\,u^\nu \xi^\rho u^\sigma.$$
No espaço plano ($R^\mu{}_{\nu\rho\sigma} = 0$), linhas de mundo inicialmente paralelas permanecem paralelas; no espaço-tempo curvo, a curvatura de Riemann cria estiramento e compressão de maré relativos inconfundíveis que nenhuma mudança de coordenadas pode remover.

## Definição

Seja $(M, g)$ uma variedade lorentziana com conexão de Levi-Civita $\nabla$ e tensor de curvatura de Riemann $R(X, Y)Z = \nabla_X \nabla_Y Z - \nabla_Y \nabla_X Z - \nabla_{[X, Y]} Z$ (componentes $R^\mu{}_{\nu\rho\sigma} = \partial_\rho \Gamma^\mu_{\sigma\nu} - \partial_\sigma \Gamma^\mu_{\rho\nu} + \Gamma^\mu_{\rho\lambda}\Gamma^\lambda_{\sigma\nu} - \Gamma^\mu_{\sigma\lambda}\Gamma^\lambda_{\rho\nu}$). Uma curva parametrizada afim $\gamma(\lambda)$ é uma **geodésica** se $\nabla_{\dot{\gamma}}\dot{\gamma} = 0$. Um campo vetorial $K$ é um **campo vetorial de Killing** se $\nabla_\mu K_\nu + \nabla_\nu K_\mu = 0$.

## Teorema

**Conservação de Killing e desvio geodésico.**
1. Ao longo de qualquer geodésica $\gamma(\tau)$ com tangente $u = \dot{\gamma}$, se $K$ é um campo vetorial de Killing, então $\frac{d}{d\tau}g(K, u) = 0$.
2. Para qualquer congruência suave a um parâmetro de geodésicas parametrizadas afim $x^\mu(s, \tau)$ com $u^\mu = \partial_\tau x^\mu$ e vetor de desvio $\xi^\mu = \partial_s x^\mu$,
$$\nabla_u \nabla_u \xi = R(u, \xi)u \quad \text{(em componentes: }\frac{D^2 \xi^\mu}{d\tau^2} = -R^\mu{}_{\nu\rho\sigma}u^\nu \xi^\rho u^\sigma\text{)}.$$

## Demonstração

Para (1), derive $g(K, u)$ ao longo de $u$ usando a compatibilidade métrica de $\nabla$ e $\nabla_u u = 0$:
$$u\bigl(g(K, u)\bigr) = g(\nabla_u K, u) + g(K, \nabla_u u) = u^\mu u^\nu \nabla_\mu K_\nu + 0 = \frac{1}{2}u^\mu u^\nu (\nabla_\mu K_\nu + \nabla_\nu K_\mu) = 0$$
pela equação de Killing.

Para (2), como $u = \partial_\tau$ e $\xi = \partial_s$ são campos vetoriais coordenados na folha bidimensional $(s, \tau) \mapsto x(s, \tau)$, seu colchete de Lie se anula: $[u, \xi] = 0$. Como a conexão de Levi-Civita é livre de torção, $\nabla_u \xi - \nabla_\xi u = [u, \xi] = 0$, logo $\nabla_u \xi = \nabla_\xi u$. Derivando novamente ao longo de $u$:
$$\nabla_u \nabla_u \xi = \nabla_u \nabla_\xi u = \bigl(\nabla_u \nabla_\xi u - \nabla_\xi \nabla_u u - \nabla_{[u, \xi]}u\bigr) + \nabla_\xi(\nabla_u u).$$
O último termo se anula porque toda curva $s = \text{const}$ é uma geodésica ($\nabla_u u = 0$), e a expressão entre colchetes é identicamente o tensor de curvatura de Riemann $R(u, \xi)u$! Em notação de índices, onde $R(X, Y)Z = X^\rho Y^\sigma Z^\nu R^\mu{}_{\nu\rho\sigma}\partial_\mu$, $R(u, \xi)u$ tem componentes $R^\mu{}_{\nu\rho\sigma} u^\nu u^\rho \xi^\sigma = -R^\mu{}_{\nu\rho\sigma} u^\nu \xi^\rho u^\sigma$ pela antissimetria nos dois últimos índices $(\rho, \sigma)$.

## Exemplo resolvido

Calcule o tempo próprio decorrido e verifique a aceleração de maré em dois cenários concretos:
1. No espaço-tempo plano ($c = 1$), um foguete viaja a velocidade constante $v = 0,6$ de $t = 0$ a $t = 10$. Sua quadrivelocidade é $u = \gamma(1, 0,6, 0, 0)$ com $\gamma = (1 - 0,36)^{-1/2} = 1,25$; o tempo próprio decorrido é $\tau = \int_0^{10} \sqrt{1 - 0,36}\,dt = 0,8 \times 10 = 8 < 10$.
2. Fora de uma massa com simetria esférica $M$ ($G = c = 1$) a uma distância radial $r$, a componente de curvatura de maré radial-radial em um referencial ortonormal em queda livre é $R^{\hat{r}}{}_{\hat{t}\hat{r}\hat{t}} = -\frac{2M}{r^3}$, enquanto a componente transversal é $R^{\hat{\theta}}{}_{\hat{t}\hat{\theta}\hat{t}} = +\frac{M}{r^3}$. Para $M = 16$, $r = 4$ e duas partículas separadas radialmente por $\xi^{\hat{r}} = 2$, a aceleração de maré radial é
$$\frac{D^2 \xi^{\hat{r}}}{d\tau^2} = -R^{\hat{r}}{}_{\hat{t}\hat{r}\hat{t}}\,\xi^{\hat{r}} = +\frac{2M}{r^3}\xi^{\hat{r}} = \frac{32}{64}\cdot 2 = +1,0$$
(estiramento radial!), enquanto uma separação transversal $\xi^{\hat{\theta}} = 2$ experimenta $\frac{D^2\xi^{\hat{\theta}}}{d\tau^2} = -\frac{M}{r^3}\xi^{\hat{\theta}} = -0,5$ (compressão transversal!).

## Contraexemplo

As geodésicas tipo tempo são apenas **localmente** maximizadoras do tempo próprio, NÃO globalmente maximizadoras assim que aparecem pontos conjugados (pontos focais)! No cilindro estático de Einstein lorentziano $\mathbb{R} \times S^2$ com métrica $ds^2 = -dt^2 + d\theta^2 + \sin^2\theta\,d\phi^2$, considere dois eventos no Polo Norte separados por $\Delta t = 2\pi$: a linha de mundo estacionária permanece no Polo Norte com $\tau = 2\pi$, enquanto uma curva tipo tempo ao longo de um círculo máximo movendo-se a velocidade $v$ em torno de $S^2$ e retornando em $\Delta t = 2\pi$ tem tempo próprio menor $\tau = 2\pi\sqrt{1 - v^2}$. Melhor ainda, em uma geodésica **tipo espaço** — ou além de um ponto conjugado de lente gravitacional onde duas geodésicas distintas conectam os mesmos dois eventos — uma geodésica pode deixar de ser um extremo global do tempo próprio! Além disso, abandonar a hipótese de **parametrização afim** introduz um termo de atrito não nulo $\nabla_{\dot{\gamma}}\dot{\gamma} = \kappa(\lambda)\dot{\gamma}$, quebrando tanto a conservação de Killing $d(K\cdot\dot{\gamma})/d\lambda = 0$ quanto a fórmula limpa do desvio geodésico.

### Erro comum

Estudantes frequentemente afirmam que uma partícula em queda livre no espaço-tempo curvo obedece a $\frac{d^2 x^\mu}{dt^2} = 0$ ou que um único símbolo de Christoffel que se anula $\Gamma^\mu_{\alpha\beta}(p) = 0$ implica espaço-tempo plano. Em qualquer ponto isolado $p$ (e até ao longo de uma geodésica inteira, via coordenadas normais de Fermi), pode-se SEMPRE fazer $\Gamma^\mu_{\alpha\beta}(p) = 0$; a curvatura gravitacional genuína reside nas **derivadas** de $\Gamma$ codificadas por $R^\mu{}_{\nu\rho\sigma}$ e detectada via desvio geodésico entre DUAS linhas de mundo vizinhas.

## Conceitos relacionados

Esta aula se baseia em variedades lorentzianas, cones de luz e estrutura causal e campos de Jacobi. Ela fornece a base para a conservação do tensor de energia-momento e as equações de campo de Einstein.
