# Potenciais retardados e propagação causal

Na eletrostática e na magnetostática, os potenciais parecem responder instantaneamente a cargas e correntes distantes. Na eletrodinâmica, porém, nenhuma influência eletromagnética pode se propagar mais rápido do que a velocidade da luz no vácuo $c$. Resolver as equações de onda não homogêneas no gauge de Lorenz para $V$ e $\mathbf{A}$ impõe automaticamente uma causalidade relativística estrita: os potenciais observados no ponto de campo $\mathbf{r}$ e no instante $t$ não dependem do que as fontes estão fazendo *agora*, mas do que cada elemento de fonte em $\mathbf{r}'$ estava fazendo no **tempo retardado** anterior $t_r = t - |\mathbf{r} - \mathbf{r}'|/c$ — precisamente cedo o suficiente para que um sinal de informação à velocidade da luz chegue a $(\mathbf{r}, t)$.

## Tempo retardado e atraso causal no cone de luz

Para um elemento de fonte na posição $\mathbf{r}'$ e um observador na posição $\mathbf{r}$ separados pela distância $\mathcal{R} = |\mathbf{r} - \mathbf{r}'|$, o atraso de percurso da luz é $\Delta t = \mathcal{R}/c$ e o **tempo retardado** é
$$t_r = t - \frac{\mathcal{R}}{c} = t - \frac{|\mathbf{r} - \mathbf{r}'|}{c}.$$
Na geometria do espaço-tempo, todos os eventos da fonte $(\mathbf{r}', t_r)$ que influenciam o observador em $(\mathbf{r}, t)$ estão estritamente sobre o **cone de luz passado** do observador $|\mathbf{r} - \mathbf{r}'| = c(t - t_r)$ com $t_r \le t$.

## Potencial escalar retardado de uma fonte variável no tempo

Substituindo a densidade de carga estática $\rho(\mathbf{r}')$ pela densidade de carga retardada $\rho(\mathbf{r}', t_r)$ obtém-se o potencial escalar retardado exato no gauge de Lorenz:
$$V(\mathbf{r}, t) = \frac{1}{4\pi\varepsilon_0} \int \frac{\rho(\mathbf{r}', t_r)}{\mathcal{R}}\,d\tau'.$$
Para uma fonte compacta e estacionária na origem com carga variável no tempo $Q(t)$ observada a uma distância $r \gg d$, $V(r, t) = k_e Q(t - r/c)/r$ — a informação de qualquer pulso de carga chega estritamente após o atraso $r/c$.

## Potencial vetor retardado e fase de atraso na zona de radiação

De modo análogo, o potencial vetor retardado exato no gauge de Lorenz é
$$\mathbf{A}(\mathbf{r}, t) = \frac{\mu_0}{4\pi} \int \frac{\mathbf{J}(\mathbf{r}', t_r)}{\mathcal{R}}\,d\tau'.$$
Para uma corrente localizada que oscila harmonicamente $\mathbf{J}(\mathbf{r}', t) = \mathbf{J}_0(\mathbf{r}')e^{-i\omega t}$, calcular em $t_r = t - \mathcal{R}/c$ insere o fator de fase espacial propagante $e^{i\omega\mathcal{R}/c} = e^{ik\mathcal{R}}$, em que $k = \omega/c = 2\pi/\lambda$. Ao longo de uma fonte de tamanho finito $d$, o atraso de fase por retardamento entre extremos opostos é $\Delta\phi = k d = 2\pi d/\lambda$.

## Definição

O tempo retardado $t_r = t - |\mathbf{r} - \mathbf{r}'|/c$ tem unidade SI segundo ($\text{s}$, dimensão $\text{T}$). A distância de percurso da luz $\mathcal{R} = |\mathbf{r} - \mathbf{r}'|$ tem unidade metro ($\text{m}$). O potencial escalar retardado $V$ tem unidade $\text{V}$, o potencial vetor retardado $\mathbf{A}$ tem unidade $\text{T}\cdot\text{m}$ e a velocidade da onda no vácuo é $c = 2{,}998 \times 10^8\text{ m/s}$ (frequentemente tomada como $3{,}00 \times 10^8\text{ m/s}$). Escolher $t_r = t - \mathcal{R}/c$ (em vez do tempo avançado matematicamente válido $t_a = t + \mathcal{R}/c$) impõe a causalidade física: os efeitos seguem as causas.

## Dedução

Considere uma fonte pontual na origem regida pela equação de onda no gauge de Lorenz $\left(\nabla^2 - \frac{1}{c^2}\frac{\partial^2}{\partial t^2}\right)V = -\frac{q(t)}{\varepsilon_0}\delta^{(3)}(\mathbf{r})$. Longe de $r = 0$, a simetria esférica fornece $\frac{1}{r}\frac{\partial^2(r V)}{\partial r^2} - \frac{1}{c^2}\frac{\partial^2(r V)}{\partial t^2} = 0$, cuja solução geral de d'Alembert é $r V(r, t) = f(t - r/c) + g(t + r/c)$. Descartando a onda acausal incidente $g(t + r/c)$ resta $V(r, t) = f(t - r/c)/r$. Quando $r \to 0$, $t - r/c \to t$; integrar $\nabla^2 V$ sobre uma pequena esfera de raio $\epsilon \to 0$ deve recuperar a singularidade de Coulomb instantânea $q(t)/(4\pi\varepsilon_0 r)$, fixando $f(t) = q(t)/(4\pi\varepsilon_0)$. Sobrepondo sobre fontes volumétricas contínuas $\rho(\mathbf{r}', t)$ e $\mathbf{J}(\mathbf{r}', t)$ obtêm-se imediatamente as integrais retardadas para $V$ e $\mathbf{A}$.

## Exemplo resolvido

Um radiofarol localizado na origem liga uma corrente oscilante $I(t) = I_0\sin(\omega t)$ em $t = 0$ com frequência $f = 50\text{ MHz}$ ($c = 3{,}00 \times 10^8\text{ m/s}$). Um observador está a uma distância $r = 120\text{ m}$. Determine o instante de chegada causal $t_{\text{arr}}$, o tempo retardado $t_r$ correspondente ao tempo de laboratório $t = 1{,}00\,\mu\text{s}$ e o atraso de fase de propagação $\Delta\phi = \omega r / c$ em radianos.

1. Atraso de percurso da luz (instante de chegada da primeira frente de onda):
$$t_{\text{arr}} = \frac{r}{c} = \frac{120\text{ m}}{3{,}00 \times 10^8\text{ m/s}} = 4{,}00 \times 10^{-7}\text{ s} = 0{,}40\,\mu\text{s}.$$
2. Tempo retardado em $t = 1{,}00\,\mu\text{s}$:
$$t_r = t - \frac{r}{c} = 1{,}00\,\mu\text{s} - 0{,}40\,\mu\text{s} = 0{,}60\,\mu\text{s}.$$
3. Atraso de fase ($\lambda = c/f = 3{,}00 \times 10^8 / (50 \times 10^6) = 6{,}00\text{ m}$):
$$\Delta\phi = \frac{2\pi r}{\lambda} = \frac{2\pi(120\text{ m})}{6{,}00\text{ m}} = 40\pi \approx 125{,}66\text{ rad} \quad (20\text{ ciclos completos}).$$
Verificação de unidades: $\text{m}/(\text{m/s}) = \text{s}$, e $(\text{rad/s})\cdot\text{m}/(\text{m/s}) = \text{rad}$.

## Casos limites e validade

- **Limite quase estático de campo próximo ($d/\lambda \ll 1$ e $r/\lambda \ll 1$):** quando o atraso de propagação $r/c$ é desprezível em comparação com o período de oscilação da fonte $T = 1/f$, $t_r \approx t$ e os potenciais retardados recaem de forma limpa nas integrais instantâneas de Coulomb e de Biot-Savart.
- **Cargas pontuais em movimento (correção de Lienard-Wiechert):** quando uma carga pontual se move com velocidade relativística $\mathbf{v}$, o tempo de trânsito finito da casca de luz ao longo da extensão da carga multiplica o denominador por $(1 - \hat{\boldsymbol{\mathcal{R}}}\cdot\mathbf{v}/c)$, produzindo os potenciais de Lienard-Wiechert.

### Erro comum

Calcular $\mathbf{E}$ e $\mathbf{B}$ a partir dos potenciais retardados derivando apenas o fator explícito $1/\mathcal{R}$ e esquecendo a derivada espacial pela regra da cadeia de $t_r = t - \mathcal{R}/c$ (especificamente $\nabla t_r = -\hat{\boldsymbol{\mathcal{R}}}/c$); esse termo da regra da cadeia é precisamente o que gera os campos de radiação eletromagnética proporcionais a $1/r$!

## Conceitos relacionados

Esta aula se apoia em Potenciais eletrodinâmicos e gauge de Lorenz e em Equação de onda eletromagnética no vácuo. Ela fornece a base para Radiação de dipolo elétrico e fórmula de Larmor.
