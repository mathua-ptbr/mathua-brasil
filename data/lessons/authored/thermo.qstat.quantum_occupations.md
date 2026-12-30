# Bósons e férmions indistinguíveis em ensembles grande canônicos

A mecânica quântica divide todas as partículas idênticas em duas classes fundamentais: os **férmions** (spin semi-inteiro), que obedecem ao princípio de exclusão de Pauli ($n_s \in \{0, 1\}$ por orbital) e os **bósons** (spin inteiro), que podem acumular arbitrariamente muitas partículas no mesmo orbital ($n_s = 0, 1, 2, \dots$). No ensemble grande canônico, cada orbital de partícula única se desacopla em um pequeno sistema independente, produzindo as leis de ocupação de **Fermi-Dirac** e **Bose-Einstein** em duas linhas de álgebra.

## Função de partição grande de orbital único para férmions e bósons

Para partículas idênticas sem interação, um microestado de muitos corpos é especificado de forma única pela listagem dos números de ocupação $\{n_s\}$ de cada orbital de partícula única $s$ de energia $\varepsilon_s$. Assim, $\Xi = \prod_s \Xi_s$, onde
$$\Xi_s^{\text{FD}} = \sum_{n=0}^{1} e^{-\beta n(\varepsilon_s - \mu)} = 1 + e^{-\beta(\varepsilon_s - \mu)}, \qquad \Xi_s^{\text{BE}} = \sum_{n=0}^{\infty} e^{-\beta n(\varepsilon_s - \mu)} = \frac{1}{1 - e^{-\beta(\varepsilon_s - \mu)}}.$$
A série geométrica bosônica converge se e somente se $\mu < \varepsilon_s$ para todo orbital.

## Números médios de ocupação de Fermi-Dirac e Bose-Einstein

Aplicando $\langle n_s \rangle = k_B T (\partial \ln \Xi_s / \partial \mu)$ obtém-se ambas as distribuições quânticas em uma fórmula unificada ($+1$ para férmions, $-1$ para bósons):
$$\langle n_s \rangle = \frac{1}{e^{\beta(\varepsilon_s - \mu)} \pm 1}.$$
Os férmions sempre satisfazem $0 \le \langle n_s \rangle \le 1$; os bósons satisfazem $\langle n_s \rangle \ge 0$ e podem ultrapassar 1 sem limite quando $\mu \to \varepsilon_s^-$.

## Limite clássico de Maxwell-Boltzmann e critério da fugacidade

Sempre que $e^{\beta(\varepsilon_s - \mu)} \gg 1$ (equivalentemente, fugacidade pequena $z = e^{\beta\mu} \ll 1$ e $\langle n_s \rangle \ll 1$), o $\pm 1$ no denominador torna-se desprezível e ambas as leis quânticas convergem para a ocupação clássica de **Maxwell-Boltzmann**:
$$\langle n_s \rangle_{\text{MB}} = e^{-\beta(\varepsilon_s - \mu)} = z e^{-\beta \varepsilon_s}.$$

## Definição

A **ocupação orbital média** $\langle n_s \rangle$ é adimensional; a energia orbital $\varepsilon_s$ e o potencial químico $\mu$ compartilham a unidade SI $\text{J}$ (ou $\text{eV}$); $\beta = 1/(k_B T)$ tem unidades de energia inversa.

## Dedução

Para um orbital único com ocupações permitidas $n \in \mathcal{A}$, $\Xi_s = \sum_{n \in \mathcal{A}} x^n$ onde $x = e^{-\beta(\varepsilon_s - \mu)}$. Como $\frac{\partial x}{\partial \mu} = \beta x$, temos
$$\langle n_s \rangle = \frac{1}{\beta}\frac{\partial \ln \Xi_s}{\partial \mu} = x \frac{\partial \ln \Xi_s}{\partial x}.$$
Para férmions, $\Xi_s = 1 + x$ dá $\langle n_s \rangle = \frac{x}{1 + x} = \frac{1}{x^{-1} + 1} = \frac{1}{e^{\beta(\varepsilon_s - \mu)} + 1}$. Para bósons ($x < 1$), $\Xi_s = (1 - x)^{-1}$ dá $\langle n_s \rangle = \frac{x}{1 - x} = \frac{1}{x^{-1} - 1} = \frac{1}{e^{\beta(\varepsilon_s - \mu)} - 1}$.

## Exemplo resolvido

Considere um orbital de energia $\varepsilon_s$ onde $\beta(\varepsilon_s - \mu) = \ln 5$, de modo que $e^{\beta(\varepsilon_s - \mu)} = 5$. Calcule $\langle n_s \rangle$ para férmions, bósons e partículas clássicas de Maxwell-Boltzmann.

Substitua $e^{\beta(\varepsilon_s - \mu)} = 5$ em cada fórmula:
$$\langle n_s \rangle_{\text{FD}} = \frac{1}{5 + 1} = \frac{1}{6} \approx 0,167, \qquad \langle n_s \rangle_{\text{MB}} = \frac{1}{5} = 0,200, \qquad \langle n_s \rangle_{\text{BE}} = \frac{1}{5 - 1} = \frac{1}{4} = 0,250.$$
Verificação dimensional: todas as ocupações são adimensionais, e $\langle n_s \rangle_{\text{FD}} < \langle n_s \rangle_{\text{MB}} < \langle n_s \rangle_{\text{BE}}$ reflete a repulsão de Pauli versus o agrupamento bosônico.

## Casos limites e validade

Quando $\beta(\varepsilon_s - \mu) \to +\infty$, $\langle n_s \rangle_{\text{FD}}$, $\langle n_s \rangle_{\text{MB}}$ e $\langle n_s \rangle_{\text{BE}}$ concordam em ordem dominante. Quando $\varepsilon_s \to \mu^+$ com $T$ fixo, $\langle n_s \rangle_{\text{FD}} \to 1/2$ suavemente, enquanto $\langle n_s \rangle_{\text{BE}} \to \infty$ (a semente da condensação de Bose-Einstein). Essas fórmulas descrevem gases quânticos *sem interação* (ideais); interações fortes entre partículas exigem métodos de quasipartículas ou de muitos corpos.

### Erro comum

Permitir $\mu > \varepsilon_0$ na fórmula de Bose-Einstein produz um número de ocupação *negativo* sem sentido $\langle n_0 \rangle < 0$. Para bósons ideais, $\mu$ é estritamente limitado superiormente pela menor energia de partícula única $\varepsilon_0$.

## Conceitos relacionados

Esta aula se baseia em Ensemble grande canônico e potencial grande e Densidade quântica de estados no espaço de momento. Ela leva diretamente a Estatística de Fermi-Dirac e energia de Fermi, Estatística de Bose-Einstein e limites do potencial químico e Partículas idênticas, bósons, férmions e exclusão de Pauli.
