# Campo magnético auxiliar H e meios lineares

No interior da matéria magnetizada, o campo magnético total $\mathbf{B}$ é gerado tanto por correntes de condução livres impostas através de fios externos ($\mathbf{J}_f$) quanto por correntes ligadas induzidas ($\mathbf{J}_b = \nabla\times\mathbf{M}$) que dependem, por sua vez, do próprio $\mathbf{B}$. Para desacoplar essa realimentação na lei de Ampère, definimos o campo magnético auxiliar $\mathbf{H} = \mathbf{B}/\mu_0 - \mathbf{M}$. Assim como o deslocamento elétrico $\mathbf{D}$ isola a carga livre na lei de Gauss, $\mathbf{H}$ isola a corrente livre na lei de Ampère. Em meios magnéticos lineares e isotrópicos, $\mathbf{M}$ é proporcional a $\mathbf{H}$, o que permite calcular $\mathbf{B} = \mu \mathbf{H}$ diretamente a partir das correntes livres e da permeabilidade $\mu$ do material.

## Lei de Ampère para correntes livres aplicada ao campo auxiliar H

Absorvendo $\mathbf{J}_b$ na definição do campo, obtém-se a lei de Ampère para $\mathbf{H}$:
$$\oint_C \mathbf{H} \cdot d\mathbf{l} = I_{f,\text{enc}}, \qquad \nabla \times \mathbf{H} = \mathbf{J}_f.$$
Em geometrias simétricas, como um solenoide longo com $n$ espiras por metro ou um toroide com $N$ espiras de raio $r$, a corrente livre determina $H$ diretamente, independentemente de qual núcleo linear preenche a bobina:
$$H_{\text{sol}} = n I, \qquad H_{\text{tor}}(r) = \frac{N I}{2\pi r}.$$

## Campo magnético B e permeabilidade relativa em meios lineares

Em um material magnético linear e isotrópico, a magnetização responde linearmente a $\mathbf{H}$: $\mathbf{M} = \chi_m \mathbf{H}$, em que $\chi_m$ é a suscetibilidade magnética adimensional. Substituindo em $\mathbf{B} = \mu_0(\mathbf{H} + \mathbf{M})$, obtém-se
$$\mathbf{B} = \mu_0(1 + \chi_m)\mathbf{H} = \mu_0 \mu_r \mathbf{H} = \mu \mathbf{H},$$
em que $\mu_r = 1 + \chi_m$ é a permeabilidade relativa e $\mu = \mu_0 \mu_r$ é a permeabilidade absoluta.

## Magnetização induzida a partir da suscetibilidade magnética

Uma vez conhecido $H$ a partir das correntes livres (ou a partir de $B$ por meio de $H = B/(\mu_0 \mu_r)$), a magnetização induzida é
$$M = \chi_m H = (\mu_r - 1) H = \frac{\mu_r - 1}{\mu_r} \frac{B}{\mu_0}.$$
Para diamagnetos ($\chi_m < 0$, $\mu_r < 1$), $\mathbf{M}$ se opõe levemente a $\mathbf{H}$; para paramagnetos ($\chi_m > 0$, $\mu_r > 1$), $\mathbf{M}$ reforça levemente $\mathbf{H}$; para ferromagnetos moles ($\mu_r \gg 1$), $\mathbf{M}$ domina $\mathbf{B}$.

## Definição

O campo magnético auxiliar é definido universalmente como $\mathbf{H} = \frac{1}{\mu_0}\mathbf{B} - \mathbf{M}$, com unidade SI ampere por metro ($\text{A/m}$, dimensão $\text{I}\cdot\text{L}^{-1}$), idêntica às unidades de $\mathbf{M}$. A densidade de corrente livre $\mathbf{J}_f$ ($\text{A/m}^2$) contabiliza apenas correntes de condução macroscópicas impostas por fontes externas. A suscetibilidade $\chi_m$ e a permeabilidade relativa $\mu_r = 1 + \chi_m$ são adimensionais, enquanto $\mu = \mu_0 \mu_r$ tem unidade $\text{T}\cdot\text{m/A} = \text{H/m}$. A orientação de $\oint \mathbf{H}\cdot d\mathbf{l} = I_{f,\text{enc}}$ segue a regra da mão direita.

## Dedução

Partimos da lei de Ampère magnetostática exata, incluindo tanto as correntes livres quanto as ligadas:
$$\nabla \times \mathbf{B} = \mu_0(\mathbf{J}_f + \mathbf{J}_b).$$
Substituindo $\mathbf{J}_b = \nabla \times \mathbf{M}$ e reunindo ambos os rotacionais no lado esquerdo:
$$\nabla \times \left(\frac{\mathbf{B}}{\mu_0} - \mathbf{M}\right) = \mathbf{J}_f.$$
Definindo $\mathbf{H} \equiv \mathbf{B}/\mu_0 - \mathbf{M}$, obtém-se $\nabla \times \mathbf{H} = \mathbf{J}_f$ e, aplicando o teorema de Stokes sobre uma superfície aberta delimitada pelo laço $C$, chega-se a $\oint_C \mathbf{H}\cdot d\mathbf{l} = I_{f,\text{enc}}$. Em um meio linear e isotrópico em que $\mathbf{M} = \chi_m \mathbf{H}$, resolvendo $\mathbf{H} = \mathbf{B}/\mu_0 - \chi_m\mathbf{H}$ para $\mathbf{B}$, obtém-se $\mathbf{B} = \mu_0(1 + \chi_m)\mathbf{H} = \mu_0\mu_r\mathbf{H}$.

## Exemplo resolvido

Uma bobina toroidal de raio médio $r = 0,10\text{ m}$ e $N = 500$ espiras conduz uma corrente estacionária $I = 0,40\text{ A}$, enrolada firmemente em torno de um núcleo linear de liga de ferro doce com permeabilidade relativa $\mu_r = 400$. Calcule $H$, $M$ e $B$ no interior do núcleo.

1. Campo auxiliar $H$ pela lei de Ampère para correntes livres:
$$H = \frac{N I}{2\pi r} = \frac{(500)(0,40\text{ A})}{2\pi(0,10\text{ m})} = \frac{200}{0,2\pi} = \frac{1000}{\pi} \approx 318,3\text{ A/m}.$$
2. Campo magnético $B$ no interior do núcleo ($\mu_0 = 4\pi \times 10^{-7}\text{ T}\cdot\text{m/A}$):
$$B = \mu_0 \mu_r H = (4\pi \times 10^{-7})(400)\left(\frac{1000}{\pi}\right) = 4 \times 10^{-7} \times 4 \times 10^5 = 0,160\text{ T}.$$
3. Magnetização induzida:
$$M = (\mu_r - 1) H = 399(318,3\text{ A/m}) \approx 1,270 \times 10^5\text{ A/m}.$$
Verificação de unidades: $\text{A}/\text{m}$ para $H$ e $M$, e $(\text{T}\cdot\text{m/A})(\text{A/m}) = \text{T}$ para $B$.

## Casos limites e validade

- **Limite do vácuo ($\chi_m = 0, \mu_r = 1$):** $\mathbf{M} = \mathbf{0}$ e $\mathbf{B} = \mu_0\mathbf{H}$, recuperando a magnetostática do espaço livre.
- **Ressalva do divergente não nulo:** Como $\nabla\cdot\mathbf{B} = 0$, tomar o divergente de $\mathbf{H} = \mathbf{B}/\mu_0 - \mathbf{M}$ fornece $\nabla\cdot\mathbf{H} = -\nabla\cdot\mathbf{M}$. Nas extremidades planas de um ímã em barra finito, $\nabla\cdot\mathbf{M} \neq 0$ atua como polos magnéticos efetivos, de modo que $\mathbf{H}$ é não nulo mesmo quando $\mathbf{J}_f = \mathbf{0}$ e aponta no sentido *oposto* a $\mathbf{M}$ no interior da barra!
- **Limite de saturação:** Ferromagnetos obedecem a $\mathbf{B} = \mu_0\mu_r\mathbf{H}$ apenas em campos moderados, antes que o alinhamento dos domínios sature.

### Erro comum

Supor que $\mathbf{H} = \mathbf{0}$ sempre que não há correntes livres ($\mathbf{J}_f = \mathbf{0}$), o que ignora o campo desmagnetizante produzido por $\nabla\cdot\mathbf{H} = -\nabla\cdot\mathbf{M}$ em ímãs permanentes finitos. Outro erro é escrever $\mathbf{B} = \mu_0\mathbf{H} + \mathbf{M}$ sem multiplicar $\mathbf{M}$ por $\mu_0$.

## Conceitos relacionados

Esta aula se apoia em Magnetização e correntes ligadas e Lei circuital de Ampère e rotacional magnetostático. Ela fornece a base para Condições de contorno magnetostáticas entre meios, Paramagnetismo, diamagnetismo e ferromagnetismo e Equações de Maxwell na forma integral e em meios materiais.
