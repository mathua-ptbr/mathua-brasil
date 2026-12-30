# Campo de deslocamento elétrico D e dielétricos lineares

Como as cargas ligadas em um dielétrico dependem do próprio campo elétrico que ajudam a criar, resolver a eletrostática na matéria acompanhando $\rho_f$ e $\rho_b$ separadamente pode se tornar circular. A introdução do campo auxiliar de deslocamento elétrico $\mathbf{D} = \varepsilon_0 \mathbf{E} + \mathbf{P}$ absorve de forma elegante a densidade de carga ligada na definição do campo, de modo que a lei de Gauss para $\mathbf{D}$ responde apenas às cargas livres controladas por baterias e eletrodos. Em dielétricos lineares, isotrópicos e homogêneos, $\mathbf{P}$ é proporcional a $\mathbf{E}$, então $\mathbf{D} = \varepsilon \mathbf{E}$ simplesmente reescala a eletrostática do vácuo pela constante dielétrica $\kappa = \varepsilon/\varepsilon_0$.

## Deslocamento elétrico e permissividade em dielétricos lineares

Em um dielétrico linear e isotrópico, a polarização segue linearmente o campo elétrico macroscópico total: $\mathbf{P} = \varepsilon_0 \chi_e \mathbf{E}$, onde $\chi_e \ge 0$ é a suscetibilidade elétrica adimensional. Substituindo em $\mathbf{D} = \varepsilon_0\mathbf{E} + \mathbf{P}$, obtém-se
$$\mathbf{D} = \varepsilon_0(1 + \chi_e)\mathbf{E} = \varepsilon_0 \kappa \mathbf{E} = \varepsilon \mathbf{E},$$
onde $\kappa = \varepsilon_r = 1 + \chi_e$ é a permissividade relativa (constante dielétrica) e $\varepsilon = \kappa\varepsilon_0$ é a permissividade absoluta.

## Polarização e suscetibilidade elétrica

Dado o campo elétrico $E$ e a constante dielétrica $\kappa$ (ou a suscetibilidade $\chi_e = \kappa - 1$), o módulo da polarização induzida é
$$P = \varepsilon_0 \chi_e E = \varepsilon_0(\kappa - 1)E = \frac{\kappa - 1}{\kappa} D.$$
Observe que a razão $P/D = (\kappa - 1)/\kappa$ tende a 0 no vácuo ($\kappa = 1$) e tende a 1 em cerâmicas de $\kappa$ muito alto, onde a carga superficial ligada praticamente blinda por completo a carga livre do eletrodo.

## Lei de Gauss para cargas livres em um capacitor preenchido com dielétrico

A lei de Gauss na matéria assume a forma compacta
$$\oint_S \mathbf{D} \cdot d\mathbf{A} = Q_{f,\text{enc}}, \qquad \nabla \cdot \mathbf{D} = \rho_f.$$
Entre placas paralelas grandes que carregam densidade superficial de carga livre $\pm \sigma_f$ e estão preenchidas com um dielétrico linear uniforme $\kappa$, a simetria fornece $D = \sigma_f$ independentemente de $\kappa$. Consequentemente, o campo elétrico cai por um fator $\kappa$ para $E = \sigma_f / (\varepsilon_0 \kappa)$; a densidade superficial ligada induzida na face do dielétrico é $\sigma_b = -\sigma_f(\kappa - 1)/\kappa$.

## Definição

O campo de deslocamento elétrico é definido universalmente (mesmo em meios não lineares ou anisotrópicos) como $\mathbf{D} = \varepsilon_0\mathbf{E} + \mathbf{P}$. Sua unidade no SI é o coulomb por metro quadrado ($\text{C/m}^2$, dimensão $\text{I}\cdot\text{T}\cdot\text{L}^{-2}$). A densidade volumétrica de carga livre $\rho_f$ ($\text{C/m}^3$) inclui todas as cargas não ligadas às moléculas do dielétrico, como cargas de condução em placas metálicas ou íons implantados. A permissividade relativa $\kappa = \varepsilon/\varepsilon_0$ e a suscetibilidade elétrica $\chi_e = \kappa - 1$ são grandezas adimensionais positivas ($\kappa \ge 1$ em equilíbrio estático).

## Dedução

Parta da lei de Gauss microscópica exata contendo a densidade de carga total $\rho = \rho_f + \rho_b$:
$$\nabla \cdot \mathbf{E} = \frac{\rho_f + \rho_b}{\varepsilon_0}.$$
Substitua a densidade volumétrica de carga ligada $\rho_b = -\nabla\cdot\mathbf{P}$:
$$\varepsilon_0 \nabla \cdot \mathbf{E} = \rho_f - \nabla \cdot \mathbf{P} \implies \nabla \cdot (\varepsilon_0 \mathbf{E} + \mathbf{P}) = \rho_f.$$
Definindo $\mathbf{D} \equiv \varepsilon_0 \mathbf{E} + \mathbf{P}$, obtém-se $\nabla\cdot\mathbf{D} = \rho_f$, e integrando sobre qualquer volume fechado por meio do teorema da divergência resulta em $\oint_S \mathbf{D}\cdot d\mathbf{A} = Q_{f,\text{enc}}$. Para um meio linear e isotrópico com $\mathbf{P} = \varepsilon_0\chi_e\mathbf{E}$, colocando $\mathbf{E}$ em evidência obtém-se imediatamente $\mathbf{D} = \varepsilon_0(1 + \chi_e)\mathbf{E} = \kappa\varepsilon_0\mathbf{E}$.

## Exemplo resolvido

Um capacitor de placas paralelas com separação $d = 2,0\text{ mm}$ possui densidade superficial de carga livre $\sigma_f = 8,854 \times 10^{-7}\text{ C/m}^2$ em suas placas e está preenchido com vidro de constante dielétrica $\kappa = 5,0$. Determine $D$, $E$, $P$ e a diferença de potencial $\Delta V$.

1. Pela lei de Gauss para carga livre, $D = \sigma_f = 8,854 \times 10^{-7}\text{ C/m}^2$.
2. Campo elétrico no interior do vidro (usando $\varepsilon_0 = 8,854 \times 10^{-12}\text{ C}^2/(\text{N}\cdot\text{m}^2)$):
$$E = \frac{D}{\kappa\varepsilon_0} = \frac{8,854 \times 10^{-7}}{5,0 \times 8,854 \times 10^{-12}} = 2,0 \times 10^4\text{ V/m} = 20\text{ kV/m}.$$
3. Módulo da polarização:
$$P = \frac{\kappa - 1}{\kappa} D = \frac{4}{5}(8,854 \times 10^{-7}) = 7,083 \times 10^{-7}\text{ C/m}^2.$$
4. Tensão entre as placas: $\Delta V = E d = (2,0 \times 10^4\text{ V/m})(2,0 \times 10^{-3}\text{ m}) = 40\text{ V}$.
Verificação de unidades: $D/(\kappa\varepsilon_0)$ tem unidades $(\text{C/m}^2)/(\text{C}^2/(\text{N}\cdot\text{m}^2)) = \text{N/C} = \text{V/m}$.

## Casos limites e validade

- **Limite do vácuo ($\chi_e \to 0, \kappa \to 1$):** $\mathbf{P} = \mathbf{0}$ e $\mathbf{D} = \varepsilon_0 \mathbf{E}$, recuperando a eletrostática padrão do vácuo.
- **Ressalva sobre o rotacional não nulo:** Diferentemente de $\mathbf{E}$, $\nabla \times \mathbf{D} = \nabla \times \mathbf{P}$ NÃO é geralmente zero nas fronteiras de dielétricos finitos! Assim, $\mathbf{D}$ é completamente determinado apenas por $\rho_f$ quando a simetria garante que $\nabla \times \mathbf{P} = \mathbf{0}$ em todos os pontos.
- **Limites não lineares e ferroelétricos:** Em campos elétricos muito intensos ou em ferroelétricos, $\mathbf{P}(\mathbf{E})$ satura ou exibe histerese, quebrando a proporcionalidade linear $\mathbf{D} = \varepsilon\mathbf{E}$.

### Erro comum

Supor que $\mathbf{D}$ é sempre igual ao campo do vácuo multiplicado por $\varepsilon_0$ para qualquer forma de dielétrico; sempre que uma fronteira dielétrica finita quebra a simetria, $\nabla \times \mathbf{P} \neq \mathbf{0}$ altera $\mathbf{D}$ mesmo que $\nabla\cdot\mathbf{D} = \rho_f$ continue valendo.

## Conceitos relacionados

Esta aula se baseia em Polarização de dielétricos e cargas ligadas e na Lei de Gauss para o fluxo elétrico. Ela fornece a base para Condições de contorno eletrostáticas entre dielétricos e Equações de Maxwell na forma integral e em meios materiais.
