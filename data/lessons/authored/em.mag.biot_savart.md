# Lei de Biot-Savart para correntes estacionárias

Assim como a lei de Coulomb constrói o campo eletrostático somando contribuições do inverso do quadrado de cada elemento de carga, a lei de Biot-Savart constrói o campo magnetostático $\mathbf{B}(\mathbf{r})$ integrando contribuições de produto vetorial de cada elemento de corrente estacionária $I\,d\mathbf{l}'$. Como cada segmento diferencial contribui com um campo que se enrola em torno do fio de acordo com a regra da mão direita, as linhas de campo magnético fecham-se sobre si mesmas em vez de começar ou terminar em fontes. A lei de Biot-Savart é exata para qualquer distribuição de corrente estacionária ($\partial\rho/\partial t = 0$, $\nabla\cdot\mathbf{J} = 0$) no vácuo e fornece campos analíticos para fios retos, arcos circulares e bobinas.

## Campo magnético de um fio reto longo

Integrando a lei de Biot-Savart ao longo de um fio reto infinitamente longo percorrido por corrente estacionária $I$ obtêm-se linhas de campo magnético circulares concêntricas ao fio, com módulo, à distância perpendicular $r > 0$:
$$B(r) = \frac{\mu_0 I}{2\pi r}.$$
Envolvendo o fio com os dedos da mão direita e apontando o polegar ao longo de $I$, obtém-se a direção azimutal $\hat{\boldsymbol{\phi}}$ de $\mathbf{B}$.

## Campo magnético no centro de uma espira ou arco de corrente circular

Para um arco circular de raio $R$ que subtende um ângulo central $\phi$ (em radianos) percorrido por corrente estacionária $I$, cada elemento $d\mathbf{l}'$ é perpendicular a $\hat{\boldsymbol{\mathcal{R}}}$ apontando para o centro, de modo que todos os elementos se somam construtivamente ao longo do eixo:
$$B_{\text{arc}} = \frac{\mu_0 I \phi}{4\pi R}.$$
Para uma espira circular completa ($\phi = 2\pi$) com $N$ espiras, isso se simplifica para $B_{\text{center}} = \mu_0 N I / (2R)$. Terminais retos radiais apontando diretamente para o centro ou afastando-se dele satisfazem $d\mathbf{l}' \times \hat{\boldsymbol{\mathcal{R}}} = \mathbf{0}$ e não contribuem com campo nesse ponto.

## Campo magnético no eixo de uma espira de corrente circular

Ao longo do eixo de simetria (eixo $z$) de uma espira circular de raio $R$ percorrida por corrente $I$ no plano $xy$, as componentes perpendiculares do campo se cancelam em torno do anel, restando um campo magnético axial
$$B_z(z) = \frac{\mu_0 I R^2}{2(z^2 + R^2)^{3/2}}.$$
Para uma bobina fina de $N$ espiras, multiplique por $N$. Observe que, ao contrário de um anel carregado cujo campo elétrico axial se anula em $z = 0$, o campo magnético axial da espira atinge seu máximo no centro $z = 0$.

## Definição

A lei de Biot-Savart para uma corrente estacionária filamentar $I$ ao longo de uma curva $C$ no vácuo é
$$\mathbf{B}(\mathbf{r}) = \frac{\mu_0}{4\pi} \int_C \frac{I\,d\mathbf{l}' \times \hat{\boldsymbol{\mathcal{R}}}}{\mathcal{R}^2}, \qquad \boldsymbol{\mathcal{R}} = \mathbf{r} - \mathbf{r}',$$
onde $\mu_0 = 4\pi \times 10^{-7}\text{ T}\cdot\text{m/A}$ (dimensão $\text{M}\cdot\text{L}\cdot\text{T}^{-2}\cdot\text{I}^{-2}$) é a permeabilidade do vácuo, $d\mathbf{l}'$ aponta ao longo da corrente convencional $I$ ($\text{A}$) e $\hat{\boldsymbol{\mathcal{R}}} = \boldsymbol{\mathcal{R}}/\mathcal{R}$ aponta do elemento fonte $\mathbf{r}'$ para o ponto de campo $\mathbf{r}$. O campo magnético $\mathbf{B}$ tem unidade SI tesla ($\text{T}$).

## Dedução

Coloque uma espira circular de raio $R$ no plano $xy$ centrada na origem com corrente $I$ no sentido anti-horário quando vista de $+z$. No ponto de campo $\mathbf{r} = (0, 0, z)$, um elemento fonte no ângulo $\phi'$ tem $\mathbf{r}' = R\hat{\mathbf{s}}$ e $d\mathbf{l}' = R\,d\phi'\,\hat{\boldsymbol{\phi}}$, resultando no vetor separação $\boldsymbol{\mathcal{R}} = z\hat{\mathbf{z}} - R\hat{\mathbf{s}}$ de módulo $\mathcal{R} = \sqrt{z^2 + R^2}$. Como $d\mathbf{l}' \perp \boldsymbol{\mathcal{R}}$, o módulo diferencial é $dB = (\mu_0 I R\,d\phi')/(4\pi\mathcal{R}^2)$. Por simetria de rotação, as componentes radiais se cancelam em torno da espira; a projeção axial carrega o fator $\sin\alpha = R/\mathcal{R}$:
$$B_z(z) = \int_0^{2\pi} \frac{\mu_0 I R\,d\phi'}{4\pi (z^2 + R^2)} \frac{R}{\sqrt{z^2 + R^2}} = \frac{\mu_0 I R^2 (2\pi)}{4\pi (z^2 + R^2)^{3/2}} = \frac{\mu_0 I R^2}{2(z^2 + R^2)^{3/2}}.$$

## Exemplo resolvido

Uma bobina circular de $N = 10$ espiras e raio $R = 0,40\text{ m}$ é percorrida por corrente estacionária $I = 5,0\text{ A}$. Calcule o campo magnético no eixo em $z = 0,30\text{ m}$.

1. Distância oblíqua: $\sqrt{z^2 + R^2} = \sqrt{0,30^2 + 0,40^2} = 0,50\text{ m}$, logo $(z^2 + R^2)^{3/2} = 0,125\text{ m}^3$.
2. Substitua na fórmula axial de Biot-Savart para $N$ espiras com $\mu_0 = 4\pi \times 10^{-7}\text{ T}\cdot\text{m/A}$:
$$B_z = \frac{N \mu_0 I R^2}{2(z^2 + R^2)^{3/2}} = \frac{10 (4\pi \times 10^{-7})(5,0)(0,16)}{2(0,125)} = \frac{3,2\pi \times 10^{-6}}{0,25} = 12,8\pi \times 10^{-6}\text{ T} \approx 40,21\,\mu\text{T}.$$
Verificação de unidades: $(\text{T}\cdot\text{m/A})\cdot\text{A}\cdot\text{m}^2/\text{m}^3 = \text{T}$.

## Casos limites e validade

- **Centro da espira ($z = 0$):** $B_z(0) = \mu_0 N I / (2R)$, coincidindo com a fórmula do arco para $\phi = 2\pi$.
- **Limite de dipolo no campo distante ($|z| \gg R$):** $(z^2 + R^2)^{3/2} \approx |z|^3$, logo $B_z \approx \frac{\mu_0}{4\pi}\frac{2(N I \pi R^2)}{|z|^3} = \frac{\mu_0}{4\pi}\frac{2\mu}{|z|^3}$, recuperando o campo exato de um dipolo magnético axial.
- **Restrição de corrente estacionária:** a lei de Biot-Savart falha para correntes que variam rapidamente, onde a corrente de deslocamento e o retardo ($t_r = t - \mathcal{R}/c$) geram campos de radiação.

### Erro comum

Usar o fator angular $z/\sqrt{z^2 + R^2}$ (proveniente do anel elétrico carregado) em vez de $R/\sqrt{z^2 + R^2}$ para a projeção axial da espira magnética, ou esquecer que segmentos retos de fio apontando diretamente para o ponto de observação não contribuem com campo, pois $d\mathbf{l}' \times \hat{\boldsymbol{\mathcal{R}}} = \mathbf{0}$.

## Conceitos relacionados

Esta aula se baseia em Força magnética de Lorentz e movimento ciclotrônico e em Densidade de corrente elétrica e continuidade de carga. Ela fornece a base para a lei circuital de Ampère e o rotacional magnetostático.
