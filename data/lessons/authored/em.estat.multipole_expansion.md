# Expansão multipolar e dipolos elétricos

Observada a distâncias muito maiores do que sua extensão física, a estrutura espacial fina de uma distribuição de carga localizada se desfoca em uma hierarquia de termos multipolares ordenados por potências de $1/r$. O termo monopolar ($1/r$) reflete a carga líquida total; quando o sistema é eletricamente neutro, como em átomos e moléculas polares, o potencial de longo alcance dominante é o termo dipolar ($1/r^2$), seguido pelo quadrupolar ($1/r^3$) e por momentos superiores. Compreender o momento de dipolo elétrico, seu campo distante e sua resposta mecânica a campos elétricos externos estabelece a base direta para a polarização dielétrica na matéria e para a radiação de antenas oscilantes.

## Momento de dipolo elétrico e potencial axial no campo distante

Um dipolo físico consiste em cargas $+q$ e $-q$ separadas pelo vetor deslocamento $\mathbf{d}$ que aponta de $-q$ para $+q$, definindo o momento de dipolo elétrico $\mathbf{p} = q\mathbf{d}$. Para uma distribuição de carga localizada geral, $\mathbf{p} = \sum_i q_i \mathbf{r}_i$ (independente da origem sempre que a carga total $Q = 0$). À distância $r \gg d$ e ângulo polar $\theta$ medido a partir de $\mathbf{p}$, o potencial dipolar é
$$V_{\text{dip}}(r, \theta) = \frac{1}{4\pi\varepsilon_0}\frac{\mathbf{p}\cdot\hat{\mathbf{r}}}{r^2} = \frac{k_e p \cos\theta}{r^2}.$$

## Módulos do campo elétrico dipolar axial e equatorial

Tomando $\mathbf{E} = -\nabla V_{\text{dip}}$ em coordenadas esféricas, obtém-se o campo elétrico dipolar:
$$\mathbf{E}_{\text{dip}}(r, \theta) = \frac{k_e p}{r^3}\bigl(2\cos\theta\,\hat{\mathbf{r}} + \sin\theta\,\hat{\boldsymbol{\theta}}\bigr).$$
Ao longo do eixo do dipolo ($\theta = 0$), o campo aponta paralelamente a $\mathbf{p}$ com módulo $E_{\text{axial}} = 2k_e p / r^3$. Ao longo da bissetriz equatorial ($\theta = 90^\circ$), o campo aponta antiparalelamente a $\mathbf{p}$ com metade da intensidade: $E_{\text{eq}} = k_e p / r^3$.

## Torque e energia potencial de um dipolo em campo uniforme

Colocado em um campo elétrico externo uniforme $\mathbf{E}$, um dipolo experimenta força resultante nula porque $+q\mathbf{E}$ e $-q\mathbf{E}$ se cancelam, mas sente um torque restaurador que tende a alinhar $\mathbf{p}$ com $\mathbf{E}$:
$$\boldsymbol{\tau} = \mathbf{p} \times \mathbf{E}, \qquad \tau = p E \sin\theta,$$
e armazena energia potencial de orientação
$$U = -\mathbf{p}\cdot\mathbf{E} = -p E \cos\theta.$$
O alinhamento ($\theta = 0^\circ$) minimiza a energia em $U = -pE$, enquanto o antialinhamento ($\theta = 180^\circ$) é um equilíbrio instável em $U = +pE$.

## Definição

O momento de dipolo elétrico de uma distribuição discreta é $\mathbf{p} = \sum_i q_i \mathbf{r}_i$, com unidade SI coulomb-metro ($\text{C}\cdot\text{m}$, dimensão $\text{I}\cdot\text{T}\cdot\text{L}$). Convenção de sinal: para um dipolo de duas cargas, $\mathbf{p}$ aponta estritamente da carga negativa para a carga positiva. O torque $\boldsymbol{\tau}$ tem unidade $\text{N}\cdot\text{m}$ ($\text{M}\cdot\text{L}^2\cdot\text{T}^{-2}$) com direção dada pela regra da mão direita para $\mathbf{p} \times \mathbf{E}$; $U$ tem unidade $\text{J}$.

## Dedução

Coloque $+q$ em $(0, 0, +d/2)$ e $-q$ em $(0, 0, -d/2)$ ao longo do eixo $z$. Calcule o potencial exato em coordenadas esféricas $(r, \theta)$ onde $r_\pm = \sqrt{r^2 \mp r d\cos\theta + d^2/4}$. Fatorando $r$ e expandindo $(1 + \epsilon)^{-1/2} = 1 - \frac{1}{2}\epsilon + O(\epsilon^2)$ para $d/r \ll 1$:
$$\frac{1}{r_\pm} = \frac{1}{r}\left(1 \pm \frac{d}{2r}\cos\theta + O\left(\frac{d^2}{r^2}\right)\right).$$
Subtraindo $1/r_-$ de $1/r_+$ cancela o termo monopolar $1/r$ e deixa
$$V(r, \theta) = k_e q\left(\frac{1}{r_+} - \frac{1}{r_-}\right) = \frac{k_e (q d)\cos\theta}{r^2} + O\left(\frac{d^3}{r^4}\right).$$
Aplicando $-\nabla V = -(\partial_r V)\hat{\mathbf{r}} - (r^{-1}\partial_\theta V)\hat{\boldsymbol{\theta}}$ obtém-se imediatamente $\mathbf{E}_{\text{dip}} = (k_e p / r^3)(2\cos\theta\,\hat{\mathbf{r}} + \sin\theta\,\hat{\boldsymbol{\theta}})$.

## Exemplo resolvido

Um dipolo elétrico de momento $p = 4.0 \times 10^{-9}\text{ C}\cdot\text{m}$ está em um campo elétrico uniforme $E = 2.5 \times 10^4\text{ N/C}$ com ângulo $\theta = 30^\circ$. Encontre o módulo do torque $\tau$ e o trabalho necessário para girar o dipolo de $\theta = 30^\circ$ até $\theta = 90^\circ$.

1. Módulo do torque:
$$\tau = p E \sin 30^\circ = (4.0 \times 10^{-9})(2.5 \times 10^4)(0.5) = 5.0 \times 10^{-5}\text{ N}\cdot\text{m} = 50\,\mu\text{N}\cdot\text{m}.$$
2. Energias potenciais: $U(30^\circ) = -pE\cos 30^\circ \approx -(1.0 \times 10^{-4})(0.8660) = -86.6\,\mu\text{J}$; $U(90^\circ) = 0$.
3. Trabalho externo: $W = U(90^\circ) - U(30^\circ) = +86.6\,\mu\text{J}$.
Verificação de unidades: $(\text{C}\cdot\text{m})(\text{N/C}) = \text{N}\cdot\text{m} = \text{J}$.

## Casos limites e validade

- **Limite de dipolo ideal (pontual) ($d \to 0, q \to \infty$ com $p = qd$ fixo):** As correções multipolares de ordem superior se anulam identicamente, tornando o potencial $1/r^2$ e o campo $1/r^3$ exatos em todo $r > 0$.
- **Colapso no campo próximo ($r \sim d$):** Quando a distância de observação é comparável à separação de cargas, os termos quadrupolar e superiores não são desprezíveis e deve-se usar a superposição exata das duas cargas.
- **Campo externo não uniforme:** Se $\mathbf{E}$ varia no espaço, o dipolo também experimenta uma força translacional resultante $\mathbf{F} = (\mathbf{p}\cdot\nabla)\mathbf{E}$, puxando dipolos alinhados para regiões de campo mais intenso.

### Erro comum

Apontar o vetor momento de dipolo elétrico $\mathbf{p}$ da carga positiva para a carga negativa (invertendo a convenção física) ou esquecer o sinal negativo em $U = -\mathbf{p}\cdot\mathbf{E}$, o que faz erroneamente o estado alinhado ser a orientação de maior energia.

## Conceitos relacionados

Esta aula se baseia em Potencial elétrico e campos eletrostáticos conservativos e em Séries de Taylor. Ela fornece a base para Polarização dielétrica e cargas ligadas e para Momentos de dipolo magnético e campos distantes.
