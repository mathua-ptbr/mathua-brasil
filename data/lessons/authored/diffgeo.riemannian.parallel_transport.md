# Transporte paralelo

O transporte paralelo move vetores da fibra ao longo de uma curva mantendo a derivada covariante nula. A compatibilidade com a métrica preserva os produtos internos, e a holonomia mede a falha do transporte em ser independente do caminho.

## Definição

Seja $\gamma:[a,b]\to M$ uma curva suave por partes em uma variedade riemanniana e seja $V$ um campo vetorial ao longo de $\gamma$. Então $V$ é paralelo ao longo de $\gamma$ se $\nabla_{\gamma'}V=0$. Em um referencial local, as componentes satisfazem
$$\frac{dV^k}{dt}+\sum_{i,j}\Gamma^k_{ij}\gamma'^iV^j=0.$$
O transporte paralelo de $\gamma(a)$ até $\gamma(b)$ é a aplicação linear resultante $P_\gamma:T_{\gamma(a)}M\to T_{\gamma(b)}M$. Se $\gamma$ é um laço com base em $p$, a composição ao longo do laço é a transformação de holonomia em $p$.

## Teorema e demonstração

**Teorema.** Para toda curva suave por partes $\gamma$ e vetor inicial $V(a)$, existe um único campo vetorial paralelo ao longo de $\gamma$. O transporte paralelo é uma isometria linear entre espaços tangentes: se $V$ e $W$ são paralelos, então $g(V,W)$ é constante ao longo de $\gamma$. Em uma variedade simplesmente conexa, o transporte paralelo é independente do caminho exatamente quando o tensor de curvatura se anula.

**Esboço da demonstração.** Em uma trivialização local, a condição de paralelismo é uma EDO linear de primeira ordem para as componentes $V^k$. A existência e a unicidade decorrem do teorema padrão de EDOs lineares em cada trecho suave; a continuidade nos vértices fornece um único vetor transportado. Pela compatibilidade com a métrica,
$$\frac d{dt}g(V,W)=g(\nabla_{\gamma'}V,W)+g(V,\nabla_{\gamma'}W)=0$$
quando ambos são paralelos, de modo que os produtos internos e os comprimentos são preservados. Para um pequeno laço em coordenadas, a holonomia é, em primeira ordem, a integral do tensor de curvatura; curvatura nula torna a conexão localmente plana e o transporte independente do caminho em domínios simplesmente conexos. Reciprocamente, uma componente não nula da curvatura produz holonomia não nula em torno de um laço suficientemente pequeno.

## Exemplo resolvido

Na esfera unitária $S^2$, o transporte paralelo ao longo de um triângulo geodésico com ângulos internos $90^\circ$, $90^\circ$ e $90^\circ$ gira um vetor tangente pelo excesso esférico $90^\circ+90^\circ+90^\circ-180^\circ=90^\circ=\pi/2$ radianos. Ao longo de um paralelo de colatitude $\theta$, a rotação de holonomia é $2\pi(1-\cos\theta)$; em $\theta=\pi/3$ isso vale $2\pi(1-1/2)=\pi$ radianos.

## Contraexemplo

No plano euclidiano, o transporte paralelo ao longo de qualquer laço fechado é a identidade. Na esfera unitária, o transporte ao longo do triângulo do octante gira um vetor tangente em $90^\circ$, de modo que o transporte do polo norte até o equador depende do caminho escolhido. Uma conexão plana sobre uma base que não é simplesmente conexa ainda pode ter holonomia não trivial ao longo de laços não contrátil.

## Erros comuns

O transporte paralelo não mantém um vetor apontando na mesma direção ambiente em $\mathbb R^3$; ele gira o vetor de modo que permaneça tangente e tenha derivada covariante nula. Além disso, curvatura nula garante independência do caminho apenas em domínios simplesmente conexos, e não em todo laço da variedade.

## Conceitos relacionados

Baseia-se na conexão de Levi-Civita. Conduz às geodésicas, à holonomia de conexões e ao teorema de Ambrose-Singer.
