# Dinâmica hamiltoniana e espaço de fase

Enquanto Lagrange descrevia um sistema por $n$ equações de segunda ordem em posições e velocidades $(q, \dot{q})$, William Rowan Hamilton transformou a mecânica, por meio de uma transformação de Legendre, em $2n$ equações simétricas de primeira ordem em posições e momentos canônicos $(q, p)$. Nesse espaço de fase $2n$-dimensional, as trajetórias nunca se cruzam, o fluxo hamiltoniano preserva estritamente o volume do espaço de fase (teorema de Liouville) e os colchetes de Poisson fornecem a ponte clássica exata para os comutadores quânticos e a mecânica estatística.

## Definição

Dada a lagrangiana $L(q, \dot{q}, t)$ e os momentos canônicos $p_j = \partial L/\partial \dot{q}_j$ (invertidos para expressar $\dot{q}_j(q, p, t)$), a hamiltoniana ($\text{J}$, dimensão $[M][L]^2[T]^{-2}$) é a transformação de Legendre
$$H(q, p, t) = \sum_{j=1}^{n} p_j\dot{q}_j - L(q, \dot{q}, t).$$
As equações canônicas do movimento de Hamilton são
$$\dot{q}_j = \frac{\partial H}{\partial p_j}, \qquad \dot{p}_j = -\frac{\partial H}{\partial q_j} \qquad (j = 1, \dots, n).$$
Para quaisquer duas funções do espaço de fase $f(q, p)$ e $g(q, p)$, o colchete de Poisson canônico é $\{f, g\} = \sum_j\left(\frac{\partial f}{\partial q_j}\frac{\partial g}{\partial p_j} - \frac{\partial f}{\partial p_j}\frac{\partial g}{\partial q_j}\right)$.

## Transformação de Legendre da lagrangiana para a hamiltoniana

Para formar $H(q, p)$, toda velocidade $\dot{q}_j$ deve ser eliminada em favor de $p_j$. Para uma partícula unidimensional com $L = \frac{1}{2}m\dot{x}^2 - U(x)$, $p = m\dot{x} \implies \dot{x} = p/m$, o que dá $H = p^2/(2m) + U(x)$. Em coordenadas polares, $p_r = m\dot{r}$ e $p_\theta = m r^2\dot{\theta}$, o que dá
$$H(r, \theta, p_r, p_\theta) = \frac{p_r^2}{2m} + \frac{p_\theta^2}{2mr^2} + U(r, \theta).$$

## Equações de Hamilton e retratos de espaço de fase

As equações de Hamilton produzem diretamente o campo vetorial $(\dot{q}, \dot{p})$ em cada ponto do espaço de fase. Para um oscilador harmônico $H = p^2/(2m) + \frac{1}{2}kq^2$, as curvas de $H$ constante são elipses de semieixos $a_q = \sqrt{2E/k}$ e $a_p = \sqrt{2mE}$, que encerram uma área no espaço de fase $\mathcal{A} = \pi a_q a_p = 2\pi E/\omega$ (um invariante adiabático!).

## Colchetes de Poisson e o teorema do volume de Liouville

Qualquer observável $f(q, p, t)$ evolui segundo $df/dt = \{f, H\} + \partial f/\partial t$, de modo que um $f$ independente do tempo é conservado se e somente se $\{f, H\} = 0$. Como o campo de velocidades do espaço de fase $\mathbf{u} = (\dot{q}, \dot{p})$ tem divergente nulo:
$$\nabla_{q,p}\cdot\mathbf{u} = \sum_{j=1}^{n}\left(\frac{\partial\dot{q}_j}{\partial q_j} + \frac{\partial\dot{p}_j}{\partial p_j}\right) = \sum_{j=1}^{n}\left(\frac{\partial^2 H}{\partial q_j\partial p_j} - \frac{\partial^2 H}{\partial p_j\partial q_j}\right) = 0,$$
o teorema de Liouville prova que o volume no espaço de fase de qualquer conjunto de estados permanece estritamente incompressível sob o fluxo hamiltoniano.

## Dedução

Tome a diferencial total de $H = \sum_j p_j\dot{q}_j - L(q, \dot{q}, t)$:
$$dH = \sum_j \left(p_j d\dot{q}_j + \dot{q}_j dp_j - \frac{\partial L}{\partial q_j}dq_j - \frac{\partial L}{\partial \dot{q}_j}d\dot{q}_j\right) - \frac{\partial L}{\partial t}dt.$$
Como $p_j = \partial L/\partial \dot{q}_j$, os termos $d\dot{q}_j$ se cancelam identicamente e a equação de Euler-Lagrange substitui $\partial L/\partial q_j$ por $\dot{p}_j$:
$$dH = \sum_j (\dot{q}_j dp_j - \dot{p}_j dq_j) - \frac{\partial L}{\partial t}dt.$$
Comparando com $dH = \sum_j(\frac{\partial H}{\partial q_j}dq_j + \frac{\partial H}{\partial p_j}dp_j) + \frac{\partial H}{\partial t}dt$, obtém-se imediatamente $\dot{q}_j = \partial H/\partial p_j$, $\dot{p}_j = -\partial H/\partial q_j$ e $\partial H/\partial t = -\partial L/\partial t$.

## Exemplo resolvido

Uma partícula de massa $m = 2\text{ kg}$ se move em 1D com hamiltoniana $H(q, p) = \frac{p^2}{4} + 9q^2$ (em joules, de modo que $k = 18\text{ N/m}$ e $\omega = \sqrt{18/2} = 3\text{ rad/s}$). Calcule $(\dot{q}, \dot{p})$ em $(q, p) = (2\text{ m}, 8\text{ kg}\cdot\text{m/s})$, determine a energia total $E$ e encontre a área no espaço de fase $\mathcal{A}$ encerrada por essa trajetória.

Aplique as equações de Hamilton:
$$\dot{q} = \frac{\partial H}{\partial p} = \frac{p}{2} = \frac{8}{2} = 4\text{ m/s}, \qquad \dot{p} = -\frac{\partial H}{\partial q} = -18q = -18(2) = -36\text{ N}.$$
Calcule a energia: $E = 8^2/4 + 9(2)^2 = 16 + 36 = 52\text{ J}$. A área encerrada no espaço de fase é
$$\mathcal{A} = \frac{2\pi E}{\omega} = \frac{2\pi(52)}{3} = \frac{104\pi}{3} \approx 108.91\text{ J}\cdot\text{s}.$$
Verificação dimensional: $q\cdot p$ tem unidades $(\text{m})(\text{kg}\cdot\text{m/s}) = \text{J}\cdot\text{s}$, compatível com $E/\omega$.

## Casos limites e validade

Se $q_k$ é cíclica em $H$ ($\partial H/\partial q_k = 0$), então $\dot{p}_k = 0$ imediatamente. Quando $\partial H/\partial t = 0$, $dH/dt = \{H, H\} = 0$, logo $H$ é conservada. Observe que a transformação de Legendre falha quando o hessiano $\det(\partial^2 L/\partial \dot{q}_i\partial \dot{q}_j) = 0$ (lagrangianas singulares, como nas teorias de gauge, que exigem o formalismo de vínculos de Dirac) e a conservação do volume de Liouville falha em sistemas dissipativos amortecidos, nos quais o volume do espaço de fase encolhe a uma taxa $-2\gamma$.

### Erro comum

Os estudantes frequentemente deixam velocidades $\dot{q}$ dentro de $H(q, p)$ antes de derivar, escrevendo $\partial H/\partial q$ incorretamente quando $p$ depende de $q$ (como em $p_\theta = m r^2\dot{\theta}$). Sempre expresse $H$ estritamente como função apenas de $(q, p)$ antes de aplicar as equações de Hamilton!

## Conceitos relacionados

Esta aula se baseia na mecânica lagrangiana para sistemas físicos e nas equações de Hamilton. Ela dá suporte direto a Variedades simpléticas e formas duplas não degeneradas e ao Conjunto microcanônico e volume do espaço de fase.
