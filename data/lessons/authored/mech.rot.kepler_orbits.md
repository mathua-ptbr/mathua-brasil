# Leis de Kepler e mecânica orbital

Johannes Kepler destilou décadas de observações planetárias a olho nu de Tycho Brahe em três leis geométricas precisas, e Isaac Newton provou que elas decorrem inevitavelmente da gravitação do inverso do quadrado. Hoje, essas mesmas equações governam cada satélite, transferência interplanetária e levantamento de exoplanetas: a equação vis-viva fixa a velocidade orbital em cada ponto de uma elipse, a terceira lei de Kepler relaciona o período orbital ao semieixo maior e as transferências de Hohmann movem naves espaciais entre órbitas com o mínimo de combustível.

## Definição

Para um corpo pequeno de massa $m \ll M$ orbitando uma massa central $M$ com parâmetro gravitacional $\mu_G = GM$ ($\text{m}^3/\text{s}^2$, dimensão $[L]^3[T]^{-2}$), a trajetória orbital em coordenadas polares $(r, \theta)$ medidas a partir do periapsis é uma seção cônica:
$$r(\theta) = \frac{p}{1 + \varepsilon\cos\theta}, \qquad p = \frac{L^2}{m^2\mu_G},$$
com semilatus reto $p > 0$ ($\text{m}$) e excentricidade adimensional $\varepsilon \ge 0$ ($\varepsilon = 0$ círculo, $0 < \varepsilon < 1$ elipse, $\varepsilon = 1$ parábola, $\varepsilon > 1$ hipérbole). Para uma elipse com semieixo maior $a$ ($\text{m}$), o periapsis é $r_p = a(1 - \varepsilon)$, o apoapsis é $r_a = a(1 + \varepsilon)$ e $a = (r_p + r_a)/2$.

## As três leis de Kepler e os períodos orbitais

A primeira lei de Kepler afirma que órbitas ligadas são elipses com $M$ em um dos focos. A segunda lei afirma que o vetor raio varre áreas iguais em tempos iguais ($dA/dt = L/(2m) = \text{const}$), forçando $r_p v_p = r_a v_a$ nos apsides. A terceira lei de Kepler relaciona o período orbital $T$ ($\text{s}$) ao semieixo maior $a$:
$$T^2 = \frac{4\pi^2}{\mu_G}a^3 \implies \frac{T_2}{T_1} = \left(\frac{a_2}{a_1}\right)^{3/2}.$$

## Equação vis-viva e energia orbital

A energia orbital específica total ($\text{J/kg}$) de uma órbita elíptica depende estritamente do semieixo maior $a$, nunca da excentricidade $\varepsilon$:
$$\frac{E}{m} = \frac{1}{2}v^2 - \frac{\mu_G}{r} = -\frac{\mu_G}{2a} \iff v^2 = \mu_G\left(\frac{2}{r} - \frac{1}{a}\right).$$
Para uma órbita circular ($r = a$), isso se reduz a $v_c = \sqrt{\mu_G/r}$, $K = -E$ e $U = 2E$ (o teorema do virial gravitacional).

## Velocidades nos apsides e transferências orbitais de Hohmann

Comparando o periapsis e o apoapsis, obtém-se $v_p / v_a = r_a / r_p = (1 + \varepsilon)/(1 - \varepsilon)$. Para transferir entre duas órbitas circulares coplanares de raios $r_1 < r_2$, uma transferência de Hohmann usa uma elipse intermediária com $r_p = r_1$, $r_a = r_2$ e semieixo maior $a_t = (r_1 + r_2)/2$; o impulso de queima inicial necessário é $\Delta v_1 = \sqrt{\mu_G(2/r_1 - 1/a_t)} - \sqrt{\mu_G/r_1}$.

## Dedução

No periapsis $r_p$ e no apoapsis $r_a$, a velocidade radial se anula ($\dot{r} = 0$), então a conservação do momento angular dá $r_p v_p = r_a v_a$ e a conservação de energia dá
$$\frac{1}{2}v_p^2 - \frac{\mu_G}{r_p} = \frac{1}{2}v_a^2 - \frac{\mu_G}{r_a}.$$
Substitua $v_a = v_p(r_p/r_a)$ e simplifique:
$$\frac{1}{2}v_p^2\frac{r_a^2 - r_p^2}{r_a^2} = \mu_G\frac{r_a - r_p}{r_p r_a} \implies v_p^2 = \frac{2\mu_G r_a}{r_p(r_p + r_a)} = \frac{\mu_G r_a}{a r_p}.$$
Inserindo $v_p^2$ de volta em $E/m$, obtém-se $E/m = \frac{\mu_G}{r_p}\left(\frac{r_a}{2a} - 1\right) = -\frac{\mu_G}{2a}$, pois $r_p + r_a = 2a$. Para uma órbita circular ($r = a$), o equilíbrio centrípeto $v^2/a = \mu_G/a^2$ com $v = 2\pi a/T$ dá diretamente $T^2 = 4\pi^2 a^3/\mu_G$.

## Exemplo resolvido

Um satélite orbita um planeta com parâmetro gravitacional $\mu_G = 1.0 \times 10^{14}\text{ m}^3/\text{s}^2$ em uma órbita elíptica com periapsis $r_p = 5 \times 10^6\text{ m}$ e apoapsis $r_a = 15 \times 10^6\text{ m}$. Encontre o semieixo maior $a$, a excentricidade $\varepsilon$, a velocidade no periapsis $v_p$ e a velocidade no apoapsis $v_a$.

Calcule $a = (r_p + r_a)/2 = (5 + 15)/2 \times 10^6 = 10 \times 10^6\text{ m} = 1.0 \times 10^7\text{ m}$. A excentricidade é $\varepsilon = (r_a - r_p)/(r_a + r_p) = 10 / 20 = 0.5$. Aplique a equação vis-viva no periapsis:
$$v_p = \sqrt{10^{14}\left(\frac{2}{5 \times 10^6} - \frac{1}{10^7}\right)} = \sqrt{10^{14}(3 \times 10^{-7})} = \sqrt{3 \times 10^7} \approx 5477.23\text{ m/s}.$$
Pela conservação do momento angular, $v_a = v_p(r_p/r_a) = v_p/3 \approx 1825.74\text{ m/s}$. Verificação dimensional: $\sqrt{(\text{m}^3/\text{s}^2)/\text{m}} = \text{m/s}$.

## Casos limites e validade

Quando $\varepsilon = 0$, $r_p = r_a = a$ e $v_p = v_a = \sqrt{\mu_G/a}$. Quando $a \to \infty$ ($E \to 0$), a elipse se abre em uma parábola com $v = \sqrt{2\mu_G/r} = v_{\text{esc}}$. Para estrelas binárias de massas comparáveis $m_1$ e $m_2$, $\mu_G$ na terceira lei de Kepler deve ser substituído por $G(m_1 + m_2)$. O arrasto atmosférico, o achatamento planetário ($J_2$) e as perturbações de terceiros corpos alteram gradualmente os elementos orbitais ao longo de muitas revoluções.

### Erro comum

Os estudantes frequentemente supõem que um satélite acelera quando é impulsionado para uma órbita circular mais alta. Contraintuitivamente, uma órbita circular mais alta tem velocidade MENOR ($v_c = \sqrt{\mu_G/r}$), embora tenha energia total MAIOR ($E = -\mu_G m/(2r)$ torna-se menos negativa)—uma manifestação clássica de capacidade térmica gravitacional negativa.

## Conceitos relacionados

Esta aula se baseia em Redução da força central e potencial efetivo e em Gravitação newtoniana e lei de Gauss para a gravidade. Ela aplica a conservação do momento angular e da energia diretamente à astrofísica e à mecânica orbital.
