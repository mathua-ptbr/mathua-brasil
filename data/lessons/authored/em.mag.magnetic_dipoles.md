# Momentos de dipolo magnético e campos distantes

Como monopolos magnéticos isolados não existem, a expansão multipolar do potencial vetor magnético para qualquer distribuição de corrente estacionária localizada começa não com um termo de monopolo $1/r$, mas com o termo de dipolo magnético $1/r^2$. Consequentemente, a distâncias muito maiores que o tamanho físico da espira, toda espira de corrente localizada — desde um dínamo planetário e um ímã de barra até um elétron atômico em órbita — parece um dipolo magnético elementar caracterizado por seu vetor momento magnético $\mathbf{m}$. Seu campo magnético distante decai como $1/r^3$ com exatamente a mesma geometria angular de um campo de dipolo elétrico; sua energia em um campo externo governa a ressonância magnética e o alinhamento por torque.

## Momento de dipolo magnético de espiras planas e cargas em rotação

Para uma espira plana de $N$ espiras envolvendo uma área $A$ com corrente estacionária $I$, o momento de dipolo magnético é $\mathbf{m} = N I A \hat{\mathbf{n}}$ (orientado pela regra da mão direita ao longo da corrente). Para um fio fechado não plano arbitrário, $\mathbf{m} = \frac{1}{2} I \oint \mathbf{r}' \times d\mathbf{l}'$. Uma única carga puntiforme $q$ orbitando um círculo de raio $R$ com velocidade $v$ cria uma corrente média $I = qv/(2\pi R)$ e momento de dipolo $m = \frac{1}{2} q v R = \frac{q}{2m_p} L$, diretamente proporcional ao seu momento angular orbital $L$.

## Campos magnéticos distantes axial e equatorial de um dipolo

A uma distância esférica $r$ muito maior que o raio da espira e a um ângulo polar $\theta$ medido a partir de $\mathbf{m}$, o campo magnético de dipolo é
$$\mathbf{B}_{\text{dip}}(r, \theta) = \frac{\mu_0}{4\pi}\frac{m}{r^3}\bigl(2\cos\theta\,\hat{\mathbf{r}} + \sin\theta\,\hat{\boldsymbol{\theta}}\bigr).$$
Ao longo do eixo do dipolo ($\theta = 0^\circ$), $\mathbf{B}$ aponta paralelamente a $\mathbf{m}$ com módulo $B_{\text{axial}} = \frac{\mu_0}{4\pi}\frac{2m}{r^3}$. No plano equatorial ($\theta = 90^\circ$), $\mathbf{B}$ aponta antiparalelamente a $\mathbf{m}$ com metade da intensidade: $B_{\text{eq}} = \frac{\mu_0}{4\pi}\frac{m}{r^3}$.

## Energia potencial do dipolo magnético e trabalho de inversão de spin

Um dipolo magnético $\mathbf{m}$ imerso em um campo magnético externo uniforme $\mathbf{B}$ tem energia potencial de orientação
$$U = -\mathbf{m} \cdot \mathbf{B} = -m B \cos\theta.$$
Alinhar $\mathbf{m}$ paralelamente a $\mathbf{B}$ ($\theta = 0^\circ$) dá a energia mínima $U_{\min} = -m B$; invertê-lo completamente de forma antiparalela ($\theta = 180^\circ$) exige trabalho externo $W = U(180^\circ) - U(0^\circ) = 2 m B$.

## Definição

O momento de dipolo magnético de uma densidade de corrente localizada $\mathbf{J}(\mathbf{r}')$ é $\mathbf{m} = \frac{1}{2}\int \mathbf{r}' \times \mathbf{J}(\mathbf{r}')\,d\tau'$, com unidade SI ampère-metro quadrado ($\text{A}\cdot\text{m}^2 = \text{J/T}$, dimensão $\text{I}\cdot\text{L}^2$). A constante magnética $\mu_0/(4\pi) = 10^{-7}\text{ T}\cdot\text{m/A}$ simplifica os cálculos de campo distante de forma limpa. Convenção de sinal: $\mathbf{m}$ segue a regra da circulação da mão direita em torno da corrente convencional; $U = -\mathbf{m}\cdot\mathbf{B}$ fixa energia zero na orientação perpendicular $\theta = 90^\circ$.

## Dedução

Expanda $1/|\mathbf{r} - \mathbf{r}'| = \frac{1}{r} + \frac{\mathbf{r}'\cdot\hat{\mathbf{r}}}{r^2} + O(r'^2/r^3)$ dentro do potencial vetor no gauge de Coulomb $\mathbf{A}(\mathbf{r}) = \frac{\mu_0 I}{4\pi}\oint \frac{d\mathbf{l}'}{|\mathbf{r} - \mathbf{r}'|}$. O termo de monopolo dominante $1/r$ integra $\oint d\mathbf{l}' = \mathbf{0}$ identicamente para toda espira fechada! O termo seguinte fornece o potencial vetor do dipolo magnético:
$$\mathbf{A}_{\text{dip}}(\mathbf{r}) = \frac{\mu_0 I}{4\pi r^2} \oint (\mathbf{r}'\cdot\hat{\mathbf{r}})\,d\mathbf{l}' = \frac{\mu_0}{4\pi}\frac{\mathbf{m} \times \hat{\mathbf{r}}}{r^2},$$
onde a identidade vetorial $\oint (\mathbf{r}'\cdot\hat{\mathbf{r}})\,d\mathbf{l}' = -\hat{\mathbf{r}}\times\left(\frac{1}{2}\oint \mathbf{r}'\times d\mathbf{l}'\right)$ introduz $\mathbf{m}$. Tomando $\mathbf{m} = m\hat{\mathbf{z}}$ obtém-se $\mathbf{A}_{\text{dip}} = \frac{\mu_0 m \sin\theta}{4\pi r^2}\hat{\boldsymbol{\phi}}$, cujo rotacional em coordenadas esféricas fornece diretamente $\mathbf{B}_{\text{dip}} = \frac{\mu_0 m}{4\pi r^3}(2\cos\theta\,\hat{\mathbf{r}} + \sin\theta\,\hat{\boldsymbol{\theta}})$.

## Exemplo resolvido

Uma pequena bobina sensora circular de $N = 25$ espiras e área $A = 4,0 \times 10^{-3}\text{ m}^2$ conduz $I = 2,0\text{ A}$. Encontre seu momento de dipolo magnético $m$, a intensidade do campo distante axial em $r = 0,50\text{ m}$ e o trabalho necessário para girá-la de alinhada ($\theta = 0^\circ$) para perpendicular ($\theta = 90^\circ$) em um campo uniforme de $0,40\text{ T}$.

1. Momento de dipolo magnético: $m = N I A = (25)(2,0\text{ A})(4,0 \times 10^{-3}\text{ m}^2) = 0,20\text{ A}\cdot\text{m}^2$.
2. Campo magnético axial em $r = 0,50\text{ m}$ ($r^3 = 0,125\text{ m}^3$):
$$B_{\text{axial}} = \left(10^{-7}\text{ T}\cdot\text{m/A}\right)\frac{2(0,20\text{ A}\cdot\text{m}^2)}{0,125\text{ m}^3} = 3,2 \times 10^{-7}\text{ T} = 0,32\,\mu\text{T}.$$
3. Trabalho de rotação: $W = U(90^\circ) - U(0^\circ) = 0 - (-m B) = (0,20\text{ J/T})(0,40\text{ T}) = 0,080\text{ J} = 80\text{ mJ}$.
Verificação de unidades: $(\text{T}\cdot\text{m/A})(\text{A}\cdot\text{m}^2)/\text{m}^3 = \text{T}$, e $(\text{A}\cdot\text{m}^2)\cdot\text{T} = \text{J}$.

## Casos limites e validade

- **Validade do campo distante ($r \gg R_{\text{espira}}$):** Quando $r$ é comparável ao raio da bobina, a fórmula completa de Biot-Savart $\mu_0 N I R^2 / (2(r^2 + R^2)^{3/2})$ deve substituir a aproximação de dipolo $1/r^3$.
- **Diferença da singularidade na origem em relação a dipolos elétricos:** Dentro de uma pequena espira de corrente, o campo de contato hiperfino é $\frac{2}{3}\mu_0 \mathbf{m}\,\delta^{(3)}(\mathbf{r})$ (apontando *paralelamente* a $\mathbf{m}$), enquanto um dipolo elétrico puntiforme carrega $-\frac{1}{3\varepsilon_0}\mathbf{p}\,\delta^{(3)}(\mathbf{r})$ (apontando *antiparalelamente* a $\mathbf{p}$).

### Erro comum

Esquecer o fator 2 no eixo do dipolo ($B_{\text{axial}} = 2 B_{\text{eq}}$ a distâncias iguais), ou omitir o sinal de menos em $U = -m B \cos\theta$ e concluir que o trabalho de inversão de spin de $0^\circ$ a $180^\circ$ é $mB$ em vez de $2mB$.

## Conceitos relacionados

Esta aula se baseia em Potencial vetor magnético e gauge de Coulomb e Expansão multipolar e dipolos elétricos. Ela fornece a base para Magnetização e correntes ligadas.
