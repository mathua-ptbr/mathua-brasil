# Equações de Poisson e de Laplace em eletrostática

Na engenharia eletrostática real, as distribuições de carga em condutores raramente são conhecidas de antemão; em vez disso, conhecemos as tensões mantidas em fronteiras metálicas e queremos determinar o potencial em todo o espaço intermediário. Combinar a lei de Gauss com a relação de gradiente entre campo e potencial produz a equação de Poisson, uma equação diferencial parcial elíptica de segunda ordem que liga a curvatura de $V$ diretamente à densidade volumétrica de carga local. Em regiões sem carga, ela se reduz à equação de Laplace, cujas soluções harmônicas possuem suavidade notável e não podem sustentar máximos ou mínimos locais no interior.

## Densidade de carga a partir de um potencial polinomial via equação de Poisson

Dado um potencial explícito $V(x, y, z)$ em uma região, a equação de Poisson $\nabla^2 V = -\rho/\varepsilon_0$ atua de forma inversa para determinar a densidade volumétrica de carga necessária para sustentá-lo:
$$\rho(x, y, z) = -\varepsilon_0 \left(\frac{\partial^2 V}{\partial x^2} + \frac{\partial^2 V}{\partial y^2} + \frac{\partial^2 V}{\partial z^2}\right).$$
Densidade de carga positiva torna o laplaciano negativo (pico de potencial com concavidade para baixo), enquanto densidade de carga negativa produz curvatura positiva.

## Solução unidimensional de Laplace entre placas paralelas

Quando o potencial varia ao longo de uma única coordenada $x$ em uma região sem carga entre placas condutoras paralelas em $x = 0$ (potencial $V_1$) e $x = d$ (potencial $V_2$), a equação de Laplace se simplifica para $d^2 V/dx^2 = 0$. Integrando duas vezes, obtém-se o perfil linear
$$V(x) = V_1 + \frac{V_2 - V_1}{d}\,x,$$
que corresponde a um campo elétrico constante $E_x = -(V_2 - V_1)/d$ ao longo da região entre as placas.

## Verificação de harmonicidade e balanceamento de coeficientes em duas dimensões

Um potencial bidimensional $V(x, y)$ em uma região sem carga deve satisfazer a equação de Laplace $\partial^2 V/\partial x^2 + \partial^2 V/\partial y^2 = 0$. Para uma forma quadrática $V(x, y) = a x^2 + b y^2 + c x y + d x + e y + f$, calcular as derivadas segundas fornece $\nabla^2 V = 2a + 2b$. Portanto, o potencial é harmônico se e somente se $b = -a$, produzindo equipotenciais em forma de sela (a geometria de uma armadilha de íons quadrupolar) em vez de tigelas ou picos.

## Definição

A equação de Poisson em eletrostática é
$$\nabla^2 V = -\frac{\rho}{\varepsilon_0},$$
onde $\nabla^2 = \nabla \cdot \nabla$ é o operador laplaciano escalar (unidade SI $\text{m}^{-2}$), $V$ é o potencial elétrico ($\text{V}$), $\rho$ é a densidade volumétrica de carga ($\text{C/m}^3$, dimensão $\text{I}\cdot\text{T}\cdot\text{L}^{-3}$) e $\varepsilon_0$ é a permissividade do vácuo. Onde $\rho = 0$, isso se reduz à equação de Laplace $\nabla^2 V = 0$. Em simetria esférica dependendo apenas de $r$, $\nabla^2 V = \frac{1}{r^2}\frac{d}{dr}\left(r^2\frac{dV}{dr}\right)$; em simetria cilíndrica dependendo apenas de $s$, $\nabla^2 V = \frac{1}{s}\frac{d}{ds}\left(s\frac{dV}{ds}\right)$.

## Dedução

Comece pela forma diferencial da lei de Gauss ($\nabla \cdot \mathbf{E} = \rho/\varepsilon_0$) juntamente com a relação eletrostática conservativa $\mathbf{E} = -\nabla V$ garantida por $\nabla \times \mathbf{E} = \mathbf{0}$. Substituindo $\mathbf{E} = -\nabla V$ na lei de Gauss, obtém-se
$$\nabla \cdot (-\nabla V) = \frac{\rho}{\varepsilon_0} \implies \nabla^2 V = -\frac{\rho}{\varepsilon_0}.$$
Em coordenadas cartesianas, expandir o divergente do gradiente fornece $\partial_x^2 V + \partial_y^2 V + \partial_z^2 V = -\rho/\varepsilon_0$. Fazendo $\rho = 0$ no espaço sem fontes, obtém-se imediatamente a equação de Laplace $\nabla^2 V = 0$. Como o laplaciano mede a diferença entre $V(\mathbf{r})$ e sua média em uma esfera infinitesimal ao redor, $\nabla^2 V = 0$ força cada ponto interior a ser igual à média de seus vizinhos, proibindo extremos estritos no interior (teorema de Earnshaw).

## Exemplo resolvido

Dentro de uma camada de depleção de um semicondutor de largura $d$, o potencial eletrostático é $V(x, y) = 400 x^2 - 150 y^2 + 60 xy$ (volts, com $x, y$ em metros). Calcule $\nabla^2 V$ e a densidade de carga correspondente $\rho/\varepsilon_0$ em $\text{V/m}^2$.

1. Derive duas vezes em cada coordenada:
$$\frac{\partial^2 V}{\partial x^2} = 800\text{ V/m}^2, \qquad \frac{\partial^2 V}{\partial y^2} = -300\text{ V/m}^2, \qquad \frac{\partial^2 V}{\partial z^2} = 0.$$
2. Some para obter o laplaciano:
$$\nabla^2 V = 800 - 300 = 500\text{ V/m}^2.$$
3. Aplique a equação de Poisson $\rho/\varepsilon_0 = -\nabla^2 V = -500\text{ V/m}^2$, logo $\rho = -500\varepsilon_0 \approx -4,43\text{ nC/m}^3$.
Verificação de unidades: $\varepsilon_0 \nabla^2 V$ tem unidades $(\text{C}^2/(\text{N}\cdot\text{m}^2))(\text{N}\cdot\text{m}/(\text{C}\cdot\text{m}^2)) = \text{C/m}^3$.

## Casos limites e validade

- **Limite de carga nula ($\rho \to 0$):** a equação de Poisson se reduz continuamente à equação de Laplace, e qualquer laplaciano não nulo indica que deve existir carga espacial naquela região.
- **Armadilha das coordenadas curvilíneas:** em coordenadas cilíndricas ou esféricas, $d^2 V/dr^2 = 0$ NÃO é a equação de Laplace; é preciso incluir os fatores métricos que fornecem $V(s) = A\ln s + B$ (cilíndrica) e $V(r) = A/r + B$ (esférica).
- **Regime estático:** em altas frequências, onde a corrente de deslocamento importa, o potencial escalar satisfaz a equação de onda não homogênea $\nabla^2 V - \frac{1}{c^2}\frac{\partial^2 V}{\partial t^2} = -\rho/\varepsilon_0$ (no gauge de Lorenz) em vez da equação de Poisson.

### Erro comum

Escrever $\nabla^2 V = +\rho/\varepsilon_0$ sem o sinal de menos, ou aplicar a fórmula cartesiana unidimensional $d^2 V/dr^2 = 0$ a geometrias esféricas ou cilíndricas coaxiais em vez de usar o laplaciano curvilíneo completo.

## Conceitos relacionados

Esta aula se baseia na lei de Gauss para o fluxo elétrico, em Potencial elétrico e campos eletrostáticos conservativos e na equação de Laplace. Ela fornece a base para os Teoremas de unicidade para potenciais eletrostáticos.
