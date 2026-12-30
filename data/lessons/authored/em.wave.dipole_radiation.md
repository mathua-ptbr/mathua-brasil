# Radiação de dipolo elétrico e fórmula de Larmor

Cargas estacionárias produzem campos de Coulomb estáticos que decaem como $1/r^2$, e cargas em movimento uniforme carregam os campos consigo sem dissipar energia para o infinito. Apenas cargas **aceleradas** — como elétrons oscilando ao longo de uma antena de rádio — destacam ondas eletromagnéticas auto-sustentáveis de $1/r$ cujo fluxo de Poynting decai como $1/r^2$, transportando potência finita não nula permanentemente através de esferas arbitrariamente grandes! O sistema radiante mais simples é um dipolo elétrico oscilante, cuja escala de frequência $\omega^4$ explica por que comprimentos de onda azuis mais curtos espalham-se muito mais fortemente do que a luz vermelha na atmosfera terrestre (espalhamento de Rayleigh). Para uma única carga acelerada não relativística, o mesmo mecanismo exato fornece a **fórmula de potência de Larmor**.

## Potência radiada por dipolo elétrico oscilante e lei da quarta potência da frequência

Um dipolo elétrico ideal oscilando harmonicamente ao longo do eixo $z$ com momento $p(t) = p_0\cos(\omega t)$ emite potência eletromagnética média no tempo total através de uma esfera distante:
$$\langle P \rangle = \frac{\mu_0 p_0^2 \omega^4}{12\pi c} = \frac{p_0^2 \omega^4}{12\pi \varepsilon_0 c^3}.$$
Observe a dramática escala da quarta potência da frequência ($\langle P \rangle \propto \omega^4$): dobrar a frequência de oscilação com amplitude de dipolo fixa multiplica a potência radiada por 16.

## Padrão angular de radiação e resistência de radiação de um dipolo curto

Na zona de radiação distante ($r \gg \lambda \gg d$), os campos elétrico e magnético são transversais, em fase e decaem como $1/r$ com um perfil angular toroidal $\sin\theta$:
$$\langle S(r, \theta) \rangle = \frac{\mu_0 p_0^2 \omega^4}{32\pi^2 c}\,\frac{\sin^2\theta}{r^2}.$$
A intensidade atinge o pico ao longo do plano equatorial ($\theta = 90^\circ$) e se anula ao longo do eixo do dipolo ($\theta = 0^\circ, 180^\circ$). Para uma antena de fio curta alimentada no centro de comprimento $d \ll \lambda$ transportando corrente de pico uniforme $I_0 = \omega p_0/d$, definir $\langle P \rangle = \frac{1}{2} I_0^2 R_{\text{rad}}$ define a **resistência de radiação**
$$R_{\text{rad}} = \frac{\mu_0 c}{6\pi}\left(\frac{2\pi d}{\lambda}\right)^2 = \frac{2\pi Z_0}{3}\left(\frac{d}{\lambda}\right)^2 \approx 789.6\left(\frac{d}{\lambda}\right)^2\,\Omega \approx 80\pi^2\left(\frac{d}{\lambda}\right)^2\,\Omega.$$

## Potência de Larmor radiada por uma carga acelerada não relativística

Para uma única carga puntual $q$ movendo-se a velocidade não relativística ($v \ll c$) com magnitude de aceleração instantânea $a$, substituir $\ddot{p} = q a$ fornece a **fórmula de radiação de Larmor** instantânea:
$$P_{\text{Larmor}} = \frac{\mu_0 q^2 a^2}{6\pi c} = \frac{q^2 a^2}{6\pi \varepsilon_0 c^3}.$$
A potência radiada escala quadraticamente tanto com a carga quanto com a aceleração, independentemente da direção da aceleração.

## Definição

A amplitude do momento de dipolo $p_0 = q_0 d$ tem unidade SI $\text{C}\cdot\text{m}$, a frequência angular $\omega = 2\pi f$ tem unidade $\text{rad/s}$, o ângulo polar $\theta$ é medido a partir do eixo de oscilação do dipolo $\hat{\mathbf{z}}$, a potência radiada $P$ tem unidade watt ($\text{W}$), a resistência de radiação $R_{\text{rad}}$ tem unidade ohm ($\Omega$) e a aceleração da carga $a$ tem unidade $\text{m/s}^2$. A impedância do espaço livre é $Z_0 = \mu_0 c \approx 376.73\,\Omega \approx 120\pi\,\Omega$.

## Dedução

Para um dipolo oscilante $\mathbf{p}(t) = p_0\cos(\omega t)\hat{\mathbf{z}}$ de comprimento $d \ll \lambda$ observado em $r \gg \lambda$, o potencial vetor retardado é $\mathbf{A}(\mathbf{r}, t) = \frac{\mu_0}{4\pi r}\dot{\mathbf{p}}(t - r/c) = -\frac{\mu_0 p_0\omega}{4\pi r}\sin(\omega(t - r/c))\hat{\mathbf{z}}$. Tomando $\mathbf{B} = \nabla\times\mathbf{A}$ e retendo apenas o termo de radiação $1/r$ (proveniente da diferenciação de $t_r = t - r/c$) obtém-se
$$\mathbf{B}_{\text{rad}} = -\frac{\mu_0 p_0 \omega^2}{4\pi c}\frac{\sin\theta}{r}\cos\bigl(\omega(t - r/c)\bigr)\hat{\boldsymbol{\phi}}, \qquad \mathbf{E}_{\text{rad}} = c\,\mathbf{B}_{\text{rad}}\times\hat{\mathbf{r}} = c B_{\text{rad}}\hat{\boldsymbol{\theta}}.$$
Calculando o vetor de Poynting médio no tempo $\langle\mathbf{S}\rangle = \frac{1}{2\mu_0} E_0 B_0\hat{\mathbf{r}} = \frac{\mu_0 p_0^2 \omega^4}{32\pi^2 c}\frac{\sin^2\theta}{r^2}\hat{\mathbf{r}}$ e integrando sobre uma esfera de raio $r$ usando $\int_0^\pi \sin^3\theta\,d\theta = \frac{4}{3}$ e $\int_0^{2\pi} d\phi = 2\pi$ obtém-se
$$\langle P \rangle = \frac{\mu_0 p_0^2 \omega^4}{32\pi^2 c}\left(\frac{8\pi}{3}\right) = \frac{\mu_0 p_0^2 \omega^4}{12\pi c}.$$
Substituindo $\langle \ddot{p}^2 \rangle = \frac{1}{2} p_0^2 \omega^4 \implies \langle P \rangle = \frac{\mu_0}{6\pi c}\langle \ddot{p}^2 \rangle$ recupera-se a fórmula de Larmor para $\ddot{p} = q a$.

## Exemplo resolvido

Uma antena de dipolo hertziano curta de comprimento $d = 0,25\text{ m}$ transmite em comprimento de onda $\lambda = 5,0\text{ m}$ ($f = 60\text{ MHz}$) com corrente de pico uniforme $I_0 = 2,0\text{ A}$. Calcule sua resistência de radiação $R_{\text{rad}}$ (usando $Z_0 = 120\pi\,\Omega$, então $R_{\text{rad}} = 80\pi^2(d/\lambda)^2$) e sua potência radiada média no tempo $\langle P \rangle$.

1. Razão $d/\lambda = 0,25 / 5,0 = 0,050$, então $(d/\lambda)^2 = 0,0025$.
2. Resistência de radiação:
$$R_{\text{rad}} = 80\pi^2 (0,0025) = 0,20\pi^2 \approx 1,974\,\Omega.$$
3. Potência radiada média no tempo:
$$\langle P \rangle = \frac{1}{2} I_0^2 R_{\text{rad}} = \frac{1}{2}(2,0\text{ A})^2 (1,974\,\Omega) \approx 3,95\text{ W}.$$
Verificação de unidades: $Z_0$ tem unidade $\Omega$ e $(d/\lambda)^2$ é adimensional, então $R_{\text{rad}}$ está em $\Omega$ e $\frac{1}{2}I_0^2 R_{\text{rad}}$ está em $\text{W}$.

## Casos limites e validade

- **Zona estática de campo próximo ($r \ll \lambda$):** Na zona próxima, os campos eletrostáticos de dipolo $1/r^3$ e os campos de indução $1/r^2$ dominam sobre o campo de radiação $1/r$, armazenando energia reativa oscilante localmente em vez de radiá-la.
- **Limite relativístico ($v \to c$):** Quando a velocidade da partícula se aproxima de $c$, a fórmula de Larmor generaliza-se para a **fórmula de Lienard**, multiplicando a potência radiada por $\gamma^4$ (para aceleração transversa de sincrotron) ou $\gamma^6$ (para aceleração longitudinal) e direcionando a radiação para frente em um cone estreito de meio ângulo $\sim 1/\gamma$.

### Erro comum

Supor que um dipolo elétrico irradia mais fortemente ao longo de seu eixo de oscilação ($\theta = 0^\circ$ é na verdade um *nulo* completo onde $\sin^2\theta = 0$, porque uma carga oscilando diretamente ao longo da linha de visada exibe aceleração transversa nula!). Outra armadilha é esquecer que $R_{\text{rad}} \approx 80\pi^2(d/\lambda)^2$ aplica-se a corrente uniforme ao longo de um dipolo hertziano curto ($d \ll \lambda$), enquanto um dipolo curto com corrente triangular tem um quarto dessa resistência ($20\pi^2(d/\lambda)^2$).

## Conceitos relacionados

Esta lição baseia-se em Potenciais retardados e propagação causal e Vetor de Poynting e balanço de energia eletromagnética. Ela fundamenta o projeto de antenas, o espalhamento de Rayleigh no céu e a física da radiação de sincrotron.
