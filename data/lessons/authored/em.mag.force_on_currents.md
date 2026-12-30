# Força magnética e torque sobre espiras de corrente

A corrente elétrica em um fio metálico consiste em incontáveis portadores de carga móveis que se deslocam juntos através da rede cristalina. Quando o fio está imerso em um campo magnético, a força de Lorentz sobre cada portador em movimento é transferida, por meio de colisões, ao condutor como um todo, produzindo uma força magnética macroscópica sobre o fio. Embora uma espira de corrente fechada em um campo magnético uniforme experimente força translacional resultante nula, lados opostos da espira são empurrados em direções opostas, criando um torque magnético resultante. Esse torque é o princípio de funcionamento de motores elétricos, galvanômetros e agulhas de bússola magnética.

## Força magnética sobre um fio retilíneo percorrido por corrente

Um segmento de fio rígido e retilíneo com vetor deslocamento $\mathbf{L}$ (orientado ao longo da corrente convencional $I$) imerso em um campo magnético uniforme $\mathbf{B}$ experimenta a força magnética de Laplace
$$\mathbf{F} = I (\mathbf{L} \times \mathbf{B}), \qquad F = I L B \sin\theta,$$
em que $\theta$ é o ângulo entre $\mathbf{L}$ e $\mathbf{B}$. Para um fio curvo em um campo não uniforme, integre $d\mathbf{F} = I\,d\mathbf{l} \times \mathbf{B}$ ao longo da trajetória.

## Momento de dipolo magnético e torque sobre uma espira de corrente

Uma bobina plana de $N$ espiras, área $A$ e corrente $I$ tem momento de dipolo magnético $\boldsymbol{\mu} = N I A \hat{\mathbf{n}}$, em que o vetor unitário normal à área $\hat{\mathbf{n}}$ é dado ao curvar os dedos da mão direita ao longo do sentido da corrente. Em um campo magnético uniforme $\mathbf{B}$, a espira sofre um torque de torção
$$\boldsymbol{\tau} = \boldsymbol{\mu} \times \mathbf{B}, \qquad \tau = N I A B \sin\theta,$$
em que $\theta$ é o ângulo entre a normal à espira $\hat{\mathbf{n}}$ e $\mathbf{B}$. O torque se anula quando a normal à espira se alinha com $\mathbf{B}$ ($\theta = 0^\circ$) e é máximo quando o plano da espira é paralelo a $\mathbf{B}$ ($\theta = 90^\circ$).

## Força por unidade de comprimento entre fios paralelos percorridos por corrente

Dois fios longos, retilíneos e paralelos, separados por uma distância $d$ e percorridos por correntes estacionárias $I_1$ e $I_2$, exercem forças magnéticas iguais e opostas por unidade de comprimento:
$$\frac{F}{L} = \frac{\mu_0 I_1 I_2}{2\pi d}, \qquad \mu_0 = 4\pi \times 10^{-7}\text{ T}\cdot\text{m/A}.$$
Correntes paralelas que fluem no mesmo sentido se **atraem**; correntes antiparalelas que fluem em sentidos opostos se **repelem**.

## Definição

O elemento de força magnética sobre uma corrente estacionária $I$ ao longo do elemento de trajetória $d\mathbf{l}$ é $d\mathbf{F} = I\,d\mathbf{l}\times\mathbf{B}$ (unidade SI $\text{N}$). O momento de dipolo magnético $\boldsymbol{\mu} = N I \mathbf{A}$ tem unidade SI $\text{A}\cdot\text{m}^2 = \text{J/T}$ (dimensão $\text{I}\cdot\text{L}^2$). O torque magnético $\boldsymbol{\tau} = \boldsymbol{\mu}\times\mathbf{B}$ tem unidade $\text{N}\cdot\text{m}$ ($\text{M}\cdot\text{L}^2\cdot\text{T}^{-2}$). Convenção de orientação: $\hat{\mathbf{n}}$ obedece à regra da circulação da mão direita em relação à corrente convencional $I$.

## Dedução

Considere um fio retilíneo de área de seção transversal $A_w$ e comprimento $L$ contendo portadores móveis com densidade $n$, carga $q$ e velocidade de deriva $\mathbf{v}_d$ ao longo de $\hat{\mathbf{L}}$. O número de portadores no interior é $N_c = n A_w L$, e cada um sofre força magnética $q(\mathbf{v}_d \times \mathbf{B})$. Somando sobre todos os portadores, obtém-se
$$\mathbf{F} = (n A_w L)\,q(\mathbf{v}_d \times \mathbf{B}) = (n q v_d A_w)(\mathbf{L}\times\mathbf{B}) = I(\mathbf{L}\times\mathbf{B}).$$
Agora coloque uma espira retangular de largura $a$ e altura $b$ percorrida por corrente $I$ em um campo $\mathbf{B}$ uniforme, com a normal à espira $\hat{\mathbf{n}}$ formando um ângulo $\theta$ com $\mathbf{B}$. Os dois lados verticais de comprimento $b$ sofrem forças iguais e opostas $F = I b B$ separadas por um braço de alavanca $a\sin\theta$, produzindo um torque de módulo $\tau = (I b B)(a\sin\theta) = I(ab)B\sin\theta = I A B\sin\theta$. Multiplicando por $N$ espiras firmemente enroladas, obtém-se $\boldsymbol{\tau} = N I \mathbf{A}\times\mathbf{B} = \boldsymbol{\mu}\times\mathbf{B}$.

## Exemplo resolvido

Uma bobina retangular de $N = 20$ espiras, largura $a = 0,15\text{ m}$ e altura $b = 0,20\text{ m}$ é percorrida por $I = 4,0\text{ A}$ em um campo magnético uniforme $B = 0,35\text{ T}$. A normal à bobina forma um ângulo $\theta = 30^\circ$ com $\mathbf{B}$. Determine o momento de dipolo magnético $\mu$ e o módulo do torque $\tau$.

1. Área da espira: $A = ab = (0,15\text{ m})(0,20\text{ m}) = 0,030\text{ m}^2$.
2. Momento de dipolo magnético:
$$\mu = N I A = (20)(4,0\text{ A})(0,030\text{ m}^2) = 2,40\text{ A}\cdot\text{m}^2.$$
3. Módulo do torque magnético:
$$\tau = \mu B \sin 30^\circ = (2,40\text{ A}\cdot\text{m}^2)(0,35\text{ T})(0,5) = 0,42\text{ N}\cdot\text{m}.$$
Verificação de unidades: $(\text{A}\cdot\text{m}^2)(\text{N}/(\text{A}\cdot\text{m})) = \text{N}\cdot\text{m}$.

## Casos limites e validade

- **Espira fechada arbitrária em $\mathbf{B}$ uniforme:** Como $\mathbf{F}_{\text{net}} = I\left(\oint d\mathbf{l}\right)\times\mathbf{B} = \mathbf{0}$, qualquer espira de corrente fechada, plana ou não plana, sofre força resultante nula em um campo magnético uniforme (apenas torque).
- **Limite de campo não uniforme:** Se $\mathbf{B}$ tem um gradiente espacial, a espira também sofre uma força translacional resultante $\mathbf{F} = \nabla(\boldsymbol{\mu}\cdot\mathbf{B})$ — o princípio por trás do experimento de Stern-Gerlach.
- **Força entre fios paralelos finitos:** $F/L = \mu_0 I_1 I_2/(2\pi d)$ exige comprimento de fio $L \gg d$ para que os efeitos de extremidade sejam desprezíveis.

### Erro comum

Usar o ângulo entre o *plano* da espira e $\mathbf{B}$ em $\tau = N I A B \sin\theta$ em vez do ângulo entre a *normal à área* $\hat{\mathbf{n}}$ e $\mathbf{B}$ (quando o plano da espira é paralelo a $\mathbf{B}$, $\theta = 90^\circ$ e o torque é máximo, não nulo!).

## Conceitos relacionados

Esta aula se baseia em Força magnética de Lorentz e movimento ciclotrônico e em Torque e momento angular de uma partícula. Ela fundamenta o projeto de motores elétricos, galvanômetros e a mecânica de dipolos magnéticos.
