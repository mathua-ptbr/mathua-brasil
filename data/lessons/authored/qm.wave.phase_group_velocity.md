# Relações de dispersão, velocidade de fase e velocidade de grupo

Uma onda senoidal pura e infinita não carrega sinal localizado, pois preenche todo o espaço uniformemente. Pulsos reais — trens de ondas na água, bits em fibras ópticas e pacotes de onda quânticos — são superposições de muitos números de onda que obedecem a uma relação de dispersão $\omega(k)$. Sempre que $\omega(k)$ não é estritamente linear em $k$, as cristas de fase individuais se movem com a velocidade de fase $v_p = \omega/k$, enquanto o envelope do pulso localizado e sua energia viajam com a velocidade de grupo $v_g = \mathrm{d}\omega/\mathrm{d}k$. Ondas em águas profundas, guias de onda ocos, plasmas e partículas livres de Schrödinger exibem todos $v_p$ e $v_g$ distintos.

## Relações de dispersão em diferentes meios físicos

A função $\omega(k)$ codifica a EDP de onda do meio. Cordas não dispersivas obedecem $\omega = ck$; ondas gravitacionais em águas profundas seguem $\omega = \sqrt{gk}$; guias de onda e campos de Klein-Gordon obedecem $\omega = \sqrt{\omega_c^2 + c^2 k^2}$; ondas de matéria livre não relativísticas obedecem $\omega = \hbar k^2/(2m)$.

## Velocidade de fase versus velocidade de grupo

Cristas monocromáticas avançam com $v_p(k) = \omega(k)/k$, enquanto o envelope do pacote viaja com $v_g(k) = \mathrm{d}\omega/\mathrm{d}k$. Para ondas em águas profundas, $v_g = \frac{1}{2}v_p$, de modo que as cristas surgem na parte traseira e desaparecem na frente. Para uma partícula quântica livre, $v_g = \hbar k/m = 2 v_p$ coincide com a velocidade clássica $p/m$.

## Dispersão óptica e índice de refração

Em um dielétrico com índice de refração $n(\omega)$, $k(\omega) = n(\omega)\omega/c$ fornece $v_p = c/n$ e $v_g = c/n_g$, com índice de grupo $n_g = n + \omega\,\mathrm{d}n/\mathrm{d}\omega = n - \lambda\,\mathrm{d}n/\mathrm{d}\lambda$. Dispersão normal ($\mathrm{d}n/\mathrm{d}\omega > 0$) resulta em $v_g < v_p$; dispersão anômala ($\mathrm{d}n/\mathrm{d}\omega < 0$) eleva $v_g$ acima de $v_p$.

## Definição

Para uma relação de dispersão diferenciável $\omega(k)$ que relaciona a frequência angular $\omega$ ($\mathrm{rad/s}$, dimensão $T^{-1}$) ao número de onda $k > 0$ ($\mathrm{rad/m}$, dimensão $L^{-1}$), a velocidade de fase e a velocidade de grupo ($\mathrm{m/s}$, dimensão $L T^{-1}$) são
$$v_p(k) = \frac{\omega(k)}{k}, \qquad v_g(k) = \frac{\mathrm{d}\omega}{\mathrm{d}k}.$$
Para dispersão de lei de potência $\omega = \alpha k^p$, $v_g/v_p = p$. Em óptica dispersiva, $n_g = n + \omega\,\mathrm{d}n/\mathrm{d}\omega$ (adimensional) e $v_g = c/n_g$.

## Dedução

Superponha dois modos $k_0 \pm \Delta k$ com $\omega_0 \pm \Delta\omega$ ($\Delta\omega \approx (\mathrm{d}\omega/\mathrm{d}k)\Delta k$):
$$\psi(x,t) = 2A\cos(\Delta k\,x - \Delta\omega\,t)\cos(k_0 x - \omega_0 t).$$
As cristas da portadora obedecem $k_0 x - \omega_0 t = \text{const}$ ($v_p = \omega_0/k_0$), enquanto os picos do envelope obedecem $\Delta k\,x - \Delta\omega\,t = \text{const}$ ($v_g = \Delta\omega/\Delta k \to \mathrm{d}\omega/\mathrm{d}k$).

## Exemplo resolvido

Um guia de onda obedece $\omega(k) = \sqrt{\omega_c^2 + c^2 k^2}$ com $\omega_c = 6 \times 10^9\,\mathrm{rad/s}$, $c = 3 \times 10^8\,\mathrm{m/s}$ e $k = 25\,\mathrm{rad/m}$. Calcule $\omega$, $v_p$ e $v_g$.

1. $ck = 7.5 \times 10^9\,\mathrm{rad/s} \implies \omega = \sqrt{36 + 56.25}\times 10^9 \approx 9.605 \times 10^9\,\mathrm{rad/s}$.
2. $v_p = \omega/k \approx 3.842 \times 10^8\,\mathrm{m/s} > c$; derivando $\omega^2 = \omega_c^2 + c^2 k^2$ obtém-se $v_g = c^2 k/\omega = c^2/v_p \approx 2.343 \times 10^8\,\mathrm{m/s} < c$ ($v_p v_g = c^2$, unidade $\mathrm{m^2/s^2}$).

## Casos limites e validade

Quando $k \to \infty$ no guia de onda, $v_p \to c$ e $v_g \to c$ (limite não dispersivo do vácuo). Quando $k \to 0^+$ (corte), $v_g \to 0$ enquanto $v_p \to \infty$, sem violação de causalidade. Próximo a linhas de absorção intensa, onde $\mathrm{d}^2\omega/\mathrm{d}k^2$ é grande, os pulsos se remodelam rapidamente e $v_g$ deixa de ser igual à velocidade do sinal de frente.

### Erro comum

Um equívoco frequente é afirmar que $v_p > c$ em um plasma ou guia de onda viola a relatividade especial. A velocidade de fase acompanha o padrão geométrico de fase de uma onda infinita, e não a transferência causal de energia, que se move com $v_g < c$ em regimes fracamente dispersivos.

## Conceitos relacionados

Esta aula se baseia em Superposição de ondas e frequências de batimento e em Derivada como coeficiente angular da reta tangente. Ela leva diretamente a Pacotes de onda gaussianos e dispersão.
