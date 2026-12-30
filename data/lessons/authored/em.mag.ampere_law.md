# Lei circuital de Ampère e rotacional magnetostático

Avaliar diretamente as integrais de Biot-Savart torna-se trabalhoso para fios espessos, solenoides e toroides, assim como integrar a lei de Coulomb sobre volumes é entediante sem a lei de Gauss. A lei circuital de Ampère fornece a contraparte magnetostática: a circulação do campo magnético ao longo de qualquer laço amperiano fechado depende exclusivamente da corrente elétrica estacionária líquida que atravessa a superfície delimitada por esse laço. Embora a lei de Ampère valha universalmente para todas as correntes estacionárias ($\nabla\cdot\mathbf{J} = 0$), ela permite soluções algébricas instantâneas para $\mathbf{B}$ sempre que a simetria cilíndrica, planar ou toroidal alinha $\mathbf{B}$ ao longo do laço com módulo constante.

## Corrente enlaçada e integral de linha amperiana

Para qualquer laço fechado orientado $C$ que delimita uma superfície aberta $S$, a lei circuital de Ampère na magnetostática afirma que
$$\oint_C \mathbf{B} \cdot d\mathbf{l} = \mu_0 I_{\text{enc}},$$
onde $I_{\text{enc}} = \int_S \mathbf{J}\cdot d\mathbf{A}$ é a soma algébrica das correntes que atravessam $S$. Pela regra da mão direita, enrole os dedos da mão direita no sentido de percurso de $C$: as correntes que atravessam $S$ no sentido do polegar são positivas; as correntes que atravessam em sentido oposto são negativas.

## Campo magnético no interior de um fio uniforme percorrido por corrente

Considere um condutor cilíndrico infinitamente longo de raio $R$ percorrido por uma corrente estacionária $I$ uniformemente distribuída em sua seção transversal ($J = I/(\pi R^2)$). Escolhendo um laço amperiano circular concêntrico de raio $r < R$, enlaça-se a corrente $I_{\text{enc}} = I(r^2/R^2)$, o que dá
$$B(r)(2\pi r) = \mu_0 I \frac{r^2}{R^2} \implies B(r) = \frac{\mu_0 I r}{2\pi R^2} \qquad (r \le R).$$
No interior do fio, $B$ cresce linearmente de 0 no eixo até seu valor máximo $\mu_0 I/(2\pi R)$ na superfície $r = R$, e depois decai como $1/r$ no exterior.

## Campo magnético no interior de um solenoide ideal e de um toroide

- **Solenoide longo ideal** com $n = N/L$ espiras por unidade de comprimento percorrido por corrente $I$: aplicando um laço amperiano retangular que atravessa uma parede com campo exterior desprezível, obtém-se um campo axial interior uniforme
$$B_{\text{sol}} = \mu_0 n I.$$
- **Bobina toroidal** com $N$ espiras totais percorridas por corrente $I$: um laço amperiano circular concêntrico de raio $r$ no interior do núcleo enlaça $N I$ e fornece
$$B_{\text{tor}}(r) = \frac{\mu_0 N I}{2\pi r},$$
enquanto $B = 0$ tanto no interior do furo interno quanto fora da parede externa.

## Definição

A lei de Ampère na forma integral é $\oint_C \mathbf{B}\cdot d\mathbf{l} = \mu_0 I_{\text{enc}}$ e na forma diferencial é $\nabla \times \mathbf{B} = \mu_0 \mathbf{J}$ (magnetostática). A circulação magnética $\oint \mathbf{B}\cdot d\mathbf{l}$ tem unidade SI $\text{T}\cdot\text{m}$ (dimensão $\text{M}\cdot\text{L}\cdot\text{T}^{-2}\cdot\text{I}^{-1}$), compatível com $\mu_0 I$. A densidade de espiras $n = N/L$ tem unidade SI $\text{m}^{-1}$. A orientação associa o percurso do laço $d\mathbf{l}$ à normal da superfície $d\mathbf{A}$ pela regra da mão direita.

## Dedução

Tomando o rotacional da lei de Biot-Savart para uma corrente volumétrica estacionária localizada $\mathbf{J}(\mathbf{r}')$ que satisfaz $\nabla'\cdot\mathbf{J} = 0$ e aplicando a identidade $\nabla^2(1/\mathcal{R}) = -4\pi\delta^{(3)}(\boldsymbol{\mathcal{R}})$, obtém-se a lei magnetostática diferencial
$$\nabla \times \mathbf{B}(\mathbf{r}) = \mu_0 \mathbf{J}(\mathbf{r}).$$
Integrando ambos os lados sobre qualquer superfície aberta suave $S$ delimitada pelo laço fechado $C = \partial S$ e aplicando o teorema de Stokes $\int_S (\nabla\times\mathbf{B})\cdot d\mathbf{A} = \oint_C \mathbf{B}\cdot d\mathbf{l}$, obtém-se diretamente
$$\oint_C \mathbf{B} \cdot d\mathbf{l} = \mu_0 \int_S \mathbf{J} \cdot d\mathbf{A} = \mu_0 I_{\text{enc}}.$$
Observe que $\nabla\cdot(\nabla\times\mathbf{B}) \equiv 0$ exige $\nabla\cdot\mathbf{J} = 0$, o que prova por que correntes estacionárias são necessárias para a forma magnetostática.

## Exemplo resolvido

Uma barra coletora cilíndrica longa de cobre de raio $R = 2,0\text{ cm} = 0,020\text{ m}$ conduz uma corrente estacionária uniforme $I = 80\text{ A}$. Determine o módulo do campo magnético no raio interior $r = 1,5\text{ cm} = 0,015\text{ m}$ e verifique a continuidade em $r = R$.

1. Fração da área da seção transversal enlaçada dentro de $r = 0,015\text{ m}$: $(r/R)^2 = (0,015/0,020)^2 = (3/4)^2 = 9/16$, logo $I_{\text{enc}} = 80(9/16) = 45\text{ A}$.
2. Aplique a lei de Ampère sobre a circunferência concêntrica de comprimento $2\pi r$:
$$B(0,015) = \frac{\mu_0 I_{\text{enc}}}{2\pi r} = \frac{(4\pi \times 10^{-7}\text{ T}\cdot\text{m/A})(45\text{ A})}{2\pi(0,015\text{ m})} = \frac{2 \times 10^{-7} \times 45}{0,015} = 6,0 \times 10^{-4}\text{ T} = 0,60\text{ mT}.$$
3. Verificação na superfície em $r = 0,020\text{ m}$: tanto a fórmula interior quanto a exterior fornecem $(2 \times 10^{-7})(80)/0,020 = 0,80\text{ mT}$.
Verificação de unidades: $(\text{T}\cdot\text{m/A})\cdot\text{A}/\text{m} = \text{T}$.

## Casos limites e validade

- **Limite do solenoide infinito ($L \gg R_{\text{sol}}$):** Somente quando o comprimento do solenoide excede em muito seu raio o campo exterior é desprezível; nas extremidades abertas de um solenoide longo, a simetria reduz o campo axial exatamente à metade, para $\frac{1}{2}\mu_0 n I$.
- **Correntes de carga não estacionárias ($\partial\mathbf{E}/\partial t \neq \mathbf{0}$):** Entre as placas de um capacitor em carga, $\nabla\cdot\mathbf{J} \neq 0$ quebra $\nabla\times\mathbf{B} = \mu_0\mathbf{J}$ até que a corrente de deslocamento de Maxwell $\mu_0\varepsilon_0\,\partial\mathbf{E}/\partial t$ seja adicionada.

### Erro comum

Usar a corrente total $I$ em vez da fração enlaçada $I(r^2/R^2)$ no interior de um fio espesso, ou confundir o número total de espiras $N$ com a densidade de espiras $n = N/L$ na fórmula do solenoide $B = \mu_0 n I$.

## Conceitos relacionados

Esta aula baseia-se na lei de Biot-Savart para correntes estacionárias, no teorema de Green e no rotacional de um campo planar. Ela fornece a base para o potencial vetor magnético e o gauge de Coulomb, o campo magnético auxiliar H e meios lineares, a lei de Faraday da indução eletromagnética e a corrente de deslocamento de Maxwell.
