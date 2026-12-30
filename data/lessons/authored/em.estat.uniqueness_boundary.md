# Teoremas de unicidade para potenciais eletrostáticos

Resolver analiticamente a equação de Poisson ou a equação de Laplace costuma ser difícil, mas adivinhar ou construir uma solução por simetria, separação de variáveis ou cargas-imagem só funciona de forma confiável se soubermos que a resposta é única. Os teoremas de unicidade da eletrostática garantem que, uma vez especificadas a densidade volumétrica de carga $\rho$ dentro de uma região $\Omega$ e os dados de contorno apropriados em $\partial\Omega$, no máximo um potencial ou campo elétrico satisfaz as equações governantes. Consequentemente, qualquer solução encontrada por qualquer método que obedeça à EDP e às condições de contorno é garantidamente a solução física exata.

## Propriedade do valor médio de potenciais harmônicos

Quando $\rho = 0$ dentro de uma região $\Omega$, toda solução da equação de Laplace obedece ao teorema do valor médio esférico: o potencial no centro de qualquer esfera inteiramente contida em $\Omega$ é igual à média de $V$ sobre a superfície esférica. Em duas dimensões, a mesma propriedade vale sobre circunferências; em uma malha uniforme, isso implica que cada valor harmônico interior é igual à média de seus vizinhos simétricos. Nenhum máximo ou mínimo estrito pode aparecer no interior.

## Potencial de Dirichlet no interior de uma cavidade condutora com contorno fixo

O primeiro teorema de unicidade afirma que especificar $V$ em toda a fronteira $\partial\Omega$ (dados de Dirichlet) fixa $V(\mathbf{r})$ de forma única em todo o $\Omega$. Entre esferas condutoras concêntricas em $r = a$ ($V = V_a$) e $r = b$ ($V = V_b$), sem carga no interior, a única solução harmônica radial $V(r) = A + B/r$ é completamente fixada pelos dois valores de contorno:
$$V(r) = \frac{b V_b - a V_a}{b - a} + \frac{ab(V_a - V_b)}{(b - a)\,r}.$$
Se uma cavidade vazia estiver envolvida por um único condutor a potencial uniforme $V_0$, então $V(\mathbf{r}) \equiv V_0$ é a única solução interior.

## Consistência do fluxo de Neumann e escala com a carga total do condutor

O segundo teorema de unicidade afirma que, em um volume $\Omega$ cercado por condutores e contendo densidade de carga especificada $\rho$, especificar a carga total $Q_k$ em cada condutor (ou, equivalentemente, a derivada normal $\partial V/\partial n = -\mathbf{E}\cdot\hat{\mathbf{n}}$ em $\partial\Omega$, dados de Neumann) determina de forma única o campo elétrico $\mathbf{E}$ em todo o $\Omega$ e fixa $V$ a menos de uma constante aditiva. A consistência global do fluxo exige $\oint_{\partial\Omega} (\partial V/\partial n)\,dA = -Q_{\text{enc}}/\varepsilon_0$.

## Definição

Seja $\Omega \subset \mathbb{R}^3$ um domínio conexo e limitado com fronteira $\partial\Omega$ e vetor unitário normal externo $\hat{\mathbf{n}}$. Uma **condição de contorno de Dirichlet** prescreve $V|_{\partial\Omega} = f$, enquanto uma **condição de contorno de Neumann** prescreve $\partial V/\partial n|_{\partial\Omega} = \nabla V \cdot \hat{\mathbf{n}} = g$. O potencial $V$ tem unidade SI $\text{V}$, a derivada normal $\partial V/\partial n$ tem unidade $\text{V/m}$ e o fluxo total de contorno $\oint_{\partial\Omega} \mathbf{E}\cdot d\mathbf{A}$ tem unidade $\text{V}\cdot\text{m}$.

## Dedução

Suponha que dois potenciais $V_1$ e $V_2$ satisfaçam ambos à equação de Poisson $\nabla^2 V_1 = \nabla^2 V_2 = -\rho/\varepsilon_0$ em $\Omega$. Defina a diferença $W = V_1 - V_2$ e o campo diferença $\mathbf{E}_W = -\nabla W$; então $\nabla^2 W = 0$ em $\Omega$. Aplique o teorema da divergência ao campo vetorial $W\nabla W$:
$$\int_\Omega \nabla\cdot(W\nabla W)\,d\tau = \oint_{\partial\Omega} W (\nabla W \cdot \hat{\mathbf{n}})\,dA.$$
Expandindo $\nabla\cdot(W\nabla W) = |\nabla W|^2 + W\nabla^2 W$ e usando $\nabla^2 W = 0$, obtém-se a primeira identidade de Green:
$$\int_\Omega |\nabla W|^2\,d\tau = \oint_{\partial\Omega} W \frac{\partial W}{\partial n}\,dA.$$
- Sob dados de Dirichlet ($V_1 = V_2$ em $\partial\Omega$), $W = 0$ em $\partial\Omega$, logo $\int_\Omega |\nabla W|^2\,d\tau = 0 \implies \nabla W = \mathbf{0}$ em toda parte, portanto $W \equiv 0$ e $V_1 \equiv V_2$.
- Sob dados de carga do condutor (cada condutor $k$ é equipotencial, logo $W = c_k$ em $S_k$, e $\oint_{S_k} \frac{\partial W}{\partial n}\,dA = -\Delta Q_k/\varepsilon_0 = 0$), a integral de superfície se anula novamente, forçando $\nabla W = \mathbf{0}$ e $\mathbf{E}_1 \equiv \mathbf{E}_2$.

## Exemplo resolvido

Duas cascas esféricas condutoras concêntricas de raios $a = 0{,}10\text{ m}$ e $b = 0{,}30\text{ m}$ envolvem uma região de vácuo sem carga e são mantidas a $V_a = 120\text{ V}$ e $V_b = 40\text{ V}$. Encontre o potencial único em $r = 0{,}15\text{ m}$.

1. Tente a forma harmônica com simetria esférica $V(r) = A + B/r$, que satisfaz $\nabla^2 V = 0$ para $a < r < b$.
2. Ajuste as condições de contorno de Dirichlet:
$$A + \frac{B}{0{,}10} = 120, \qquad A + \frac{B}{0{,}30} = 40.$$
Subtraindo, obtém-se $B(10 - 10/3) = 80 \implies \frac{20}{3}B = 80 \implies B = 12\text{ V}\cdot\text{m}$ e $A = 40 - 12/0{,}30 = 0\text{ V}$.
3. Pelo primeiro teorema de unicidade, $V(r) = 12/r$ é a única solução física. Em $r = 0{,}15\text{ m}$:
$$V(0{,}15) = \frac{12\text{ V}\cdot\text{m}}{0{,}15\text{ m}} = 80\text{ V}.$$
Verificação de unidades: $(\text{V}\cdot\text{m})/\text{m} = \text{V}$.

## Casos limites e validade

- **Domínios ilimitados ($r \to \infty$):** A unicidade em $\mathbb{R}^3$ exige uma condição de decaimento no infinito ($V(\mathbf{r}) \to 0$ quando $r \to \infty$); caso contrário, somar um campo uniforme $-E_0 z$ ainda resolve $\nabla^2 V = 0$.
- **Dados de Cauchy sobredeterminados:** Especificar tanto $V$ quanto $\partial V/\partial n$ arbitrariamente na mesma fronteira fechada geralmente não tem solução, pois os dados de Dirichlet sozinhos já fixam $\partial V/\partial n$.

### Erro comum

Supor que a unicidade permite prescrever independentemente tanto o potencial quanto o campo elétrico normal em uma fronteira condutora fechada, ou esquecer que os dados de Neumann deixam um deslocamento global arbitrário de tensão $V \to V + C$ indeterminado.

## Conceitos relacionados

Esta aula se baseia nas equações de Poisson e de Laplace em eletrostática e em Equilíbrio eletrostático em condutores e blindagem. Ela fornece a base para o Método das imagens em eletrostática.
