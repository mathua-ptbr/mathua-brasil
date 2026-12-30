# Potencial elétrico e campos eletrostáticos conservativos

Todo campo elétrico estático é conservativo: o trabalho realizado pelo campo ao mover uma carga de prova entre dois pontos depende apenas dos pontos inicial e final e nunca do caminho percorrido. Essa independência do caminho permite que todo o campo vetorial de três componentes $\mathbf{E}(\mathbf{r})$ seja codificado em uma única função escalar, o potencial elétrico $V(\mathbf{r})$. As diferenças de potencial medem diretamente o trabalho por unidade de carga necessário para transportar carga através de circuitos, cavidades e lacunas no vácuo, enquanto tomar o gradiente espacial negativo recupera o vetor campo elétrico em todos os pontos. Essa representação por potencial escalar vale estritamente na eletrostática, onde $\partial\mathbf{B}/\partial t = \mathbf{0}$.

## Potencial de cargas puntiformes e superposição

Com o zero do potencial fixado no infinito ($V(\infty) = 0$), uma carga puntiforme $q$ cria um potencial escalar à distância $r$ igual a
$$V(r) = \frac{1}{4\pi\varepsilon_0}\frac{q}{r} = \frac{k_e q}{r}.$$
Como $V$ é um escalar, o potencial total de várias cargas puntiformes é uma soma algébrica comum $V(\mathbf{r}) = \sum_i k_e q_i / |\mathbf{r} - \mathbf{r}_i|$, sem componentes vetoriais a decompor. Cargas positivas contribuem com potencial positivo e cargas negativas contribuem com potencial negativo.

## Trabalho realizado ao mover uma carga através de uma diferença de potencial

Mover uma carga de prova $q$ quase estaticamente do ponto $A$ ao ponto $B$ exige que um agente externo realize o trabalho
$$W_{\text{ext}}(A \to B) = q\bigl(V(B) - V(A)\bigr) = q\,\Delta V,$$
enquanto o próprio campo elétrico realiza o trabalho $W_{\text{elec}} = -q\,\Delta V = q\bigl(V(A) - V(B)\bigr)$. Quando $q$ se move livremente apenas sob a força eletrostática, a conservação de energia converte a energia potencial perdida em energia cinética: $\Delta K = -q\,\Delta V$.

## Recuperando o campo elétrico a partir do gradiente do potencial

Como $dV = -\mathbf{E}\cdot d\mathbf{l}$, o campo elétrico é igual ao negativo do gradiente do potencial elétrico:
$$\mathbf{E} = -\nabla V = -\left(\frac{\partial V}{\partial x}\hat{\mathbf{x}} + \frac{\partial V}{\partial y}\hat{\mathbf{y}} + \frac{\partial V}{\partial z}\hat{\mathbf{z}}\right).$$
Consequentemente, $\mathbf{E}$ sempre aponta perpendicularmente às superfícies equipotenciais, na direção de maior decréscimo de $V$. Entre placas paralelas grandes separadas por $d$ com diferença de potencial $\Delta V$, o módulo do campo uniforme é $E = |\Delta V|/d$.

## Definição

A diferença de potencial elétrico entre o ponto de referência $O$ e o ponto $\mathbf{r}$ é definida pela integral de linha independente do caminho
$$V(\mathbf{r}) - V(O) = -\int_O^{\mathbf{r}} \mathbf{E}(\mathbf{r}') \cdot d\mathbf{l}'.$$
O potencial $V$ tem unidade SI volt ($\text{V} = \text{J/C} = \text{kg}\cdot\text{m}^2/(\text{s}^3\cdot\text{A})$) e dimensões $\text{M}\cdot\text{L}^2\cdot\text{T}^{-3}\cdot\text{I}^{-1}$. Apenas as diferenças $\Delta V$ são fisicamente observáveis; somar qualquer constante $C$ a $V(\mathbf{r})$ deixa $\mathbf{E} = -\nabla V$ inalterado. Para distribuições de carga limitadas, a referência padrão é $V(\infty) = 0$.

## Dedução

Para uma única carga puntiforme $q$ na origem, $\mathbf{E} = k_e q \hat{\mathbf{r}}/r^2$ é puramente radial. Ao longo de qualquer caminho suave de $r_A$ a $r_B$, o deslocamento infinitesimal se projeta sobre $\hat{\mathbf{r}}$ como $\hat{\mathbf{r}} \cdot d\mathbf{l} = dr$, logo
$$\int_A^B \mathbf{E}\cdot d\mathbf{l} = \int_{r_A}^{r_B} \frac{k_e q}{r^2}\,dr = k_e q\left(\frac{1}{r_A} - \frac{1}{r_B}\right).$$
Ao longo de qualquer caminho fechado ($r_A = r_B$), $\oint \mathbf{E}\cdot d\mathbf{l} = 0$, o que, pelo teorema de Stokes, implica $\nabla \times \mathbf{E} = \mathbf{0}$. Por superposição linear, toda distribuição de carga estática satisfaz $\nabla \times \mathbf{E} = \mathbf{0}$, garantindo a existência de um potencial escalar $V$ com $\mathbf{E} = -\nabla V$. Tomando a referência em $r_A \to \infty$, obtém-se $V(r) = k_e q/r$.

## Exemplo resolvido

Em uma região do espaço, o potencial elétrico é $V(x, y) = 5x^2 - 12xy + 3y^2$ (com $V$ em volts e $x, y$ em metros). Encontre a componente $E_x$ do campo elétrico em $(x, y) = (2\text{ m}, 1\text{ m})$ e o trabalho realizado por um agente externo ao mover uma carga $q = 4\,\mu\text{C}$ de $(0, 0)$ a $(2\text{ m}, 1\text{ m})$.

1. Calcule a derivada parcial em relação a $x$:
$$E_x(x, y) = -\frac{\partial V}{\partial x} = -(10x - 12y).$$
Em $(2, 1)$: $E_x = -(20 - 12) = -8\text{ V/m}$.
2. Calcule o potencial nos extremos: $V(0, 0) = 0\text{ V}$ e $V(2, 1) = 5(4) - 12(2)(1) + 3(1) = 20 - 24 + 3 = -1\text{ V}$.
3. Trabalho externo: $W_{\text{ext}} = q\bigl(V(2, 1) - V(0, 0)\bigr) = (4 \times 10^{-6}\text{ C})(-1\text{ V}) = -4.0\,\mu\text{J}$.
Verificação de unidades: $\text{V}/\text{m} = \text{N/C}$ para $E_x$, e $\text{C}\cdot\text{V} = \text{J}$ para o trabalho.

## Casos limites e validade

- **Distribuições de carga infinitas:** Para uma linha ou folha carregada infinita, a integral a partir de $\infty$ diverge logaritmicamente ou linearmente, de modo que se deve escolher um ponto de referência finito $r_0$ onde $V(r_0) = 0$.
- **Campos magnéticos variáveis no tempo:** Quando $\partial\mathbf{B}/\partial t \neq \mathbf{0}$, a lei de Faraday dá $\nabla \times \mathbf{E} = -\partial\mathbf{B}/\partial t \neq \mathbf{0}$; $\mathbf{E}$ deixa de ser conservativo e não pode ser escrito apenas como $-\nabla V$.

### Erro comum

Esquecer o sinal de menos em $\mathbf{E} = -\nabla V$ ou confundir $W_{\text{ext}} = +q\,\Delta V$ com o trabalho realizado pelo campo elétrico $W_{\text{elec}} = -q\,\Delta V$. Outro erro frequente é tratar $V = 0$ em um ponto como implicando $\mathbf{E} = \mathbf{0}$ ali; o potencial no ponto médio entre $+q$ e $-q$ é zero, embora $\mathbf{E}$ seja grande.

## Conceitos relacionados

Esta aula se apoia em Campo elétrico e linhas de campo, Integrais de linha e Gradiente de uma função de várias variáveis. Ela fornece a base para Equações de Poisson e Laplace na eletrostática, Energia potencial eletrostática e densidade de energia do campo, Equilíbrio eletrostático em condutores e blindagem, Expansão multipolar e dipolos elétricos, Potencial de membrana, equações de Nernst e Goldman e Espectro de energia e degenerescência do átomo de hidrogênio.
