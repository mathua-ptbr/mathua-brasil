# Relação de incerteza posição-momento de Heisenberg

A mecânica clássica permite especificar posição e momento simultaneamente com precisão arbitrária. Em 1927, Werner Heisenberg provou que os estados quânticos obedecem a um limite recíproco fundamental: em conjuntos preparados de forma idêntica, os desvios padrão de posição e momento sempre satisfazem $\sigma_x \sigma_p \ge \hbar/2$. Mais do que uma falha experimental, essa desigualdade é uma consequência matemática intrínseca da dualidade de Fourier e do comutador canônico $[\hat{x}, \hat{p}] = i\hbar$, estabilizando os átomos contra o colapso eletrostático e impondo energia cinética de ponto zero em todo sistema confinado.

## Limite do desvio padrão e estados de incerteza mínima

Para qualquer estado normalizado $\psi(x)$ com $\sigma_x = \sqrt{\langle x^2\rangle - \langle x\rangle^2}$ e $\sigma_p = \sqrt{\langle p^2\rangle - \langle p\rangle^2}$, a desigualdade de Kennard-Heisenberg afirma que $\sigma_x\sigma_p \ge \hbar/2$. A igualdade vale exclusivamente para pacotes de onda gaussianos sem chirp.

## Estimativas de energia de confinamento de ponto zero

Confinar uma partícula de massa $m$ a uma escala $\Delta x$ força $\sigma_p \ge \hbar/(2\Delta x)$ e energia cinética mínima $K_{\min} \sim \sigma_p^2/(2m) \ge \hbar^2/(8 m\Delta x^2)$. Minimizar $K_{\min} + V(\Delta x)$ fornece estimativas de ordem unitária para as energias de estado fundamental de átomos e osciladores.

## Incerteza energia-tempo e alargamento de linhas espectrais

Um estado instável que decai com tempo de vida $\tau$ exibe uma largura espectral de energia lorentziana $\Delta E \ge \hbar/(2\tau)$ (FWHM $\Gamma = \hbar/\tau$), observada diretamente nas larguras de linha atômicas naturais e nas ressonâncias de partículas de vida curta.

## Definição

Em $L^2(\mathbb{R})$ com $\hat{x}$ ($\mathrm{m}$, dimensão $L$), $\hat{p} = -i\hbar\,\mathrm{d}/\mathrm{d}x$ ($\mathrm{kg\cdot m/s}$) e $\hbar = 1.0546 \times 10^{-34}\,\mathrm{J\cdot s} = 6.5821 \times 10^{-16}\,\mathrm{eV\cdot s}$,
$$\sigma_x \sigma_p \ge \frac{\hbar}{2}, \qquad \Delta E\,\Delta t \ge \frac{\hbar}{2},$$
onde $\sigma_x \sigma_p$ tem unidades de ação ($\mathrm{J\cdot s}$, dimensão $M L^2 T^{-1}$).

## Dedução

Desloque as coordenadas de modo que $\langle x\rangle = \langle p\rangle = 0$. Para $\lambda$ real, a não negatividade dá $0 \le \|(\hat{x} + i\lambda\hat{p})\psi\|^2 = \sigma_p^2\lambda^2 - \hbar\lambda + \sigma_x^2$ (usando $[\hat{x}, \hat{p}] = i\hbar$). Seu discriminante deve satisfazer $\hbar^2 - 4\sigma_x^2\sigma_p^2 \le 0$, provando $\sigma_x\sigma_p \ge \hbar/2$, com igualdade se e somente se $(\hat{x} + i\lambda\hat{p})\psi = 0$ (gaussiana).

## Exemplo resolvido

Um nível atômico excitado tem tempo de vida $\tau = 2.0\,\mathrm{ns}$; separadamente, uma partícula está confinada a $\sigma_x = 0.50\,\mathrm{nm}$. Usando $\hbar = 6.58 \times 10^{-16}\,\mathrm{eV\cdot s}$ e $\hbar c = 197.3\,\mathrm{eV\cdot nm}$, encontre $\Delta E_{\min}$ e $\sigma_{p,\min}c$.

1. Largura de energia: $\Delta E_{\min} = \hbar/(2\tau) = (6.58 \times 10^{-16})/(4.0 \times 10^{-9}) = 1.645 \times 10^{-7}\,\mathrm{eV} \approx 0.165\,\mu\mathrm{eV}$. Verificação de unidades: $(\mathrm{eV\cdot s})/\mathrm{s} = \mathrm{eV}$.
2. Limite de momento: $\sigma_{p,\min}c = \hbar c/(2\sigma_x) = 197.3/(1.00) = 197.3\,\mathrm{eV}$, logo $\sigma_{p,\min} = 197.3\,\mathrm{eV}/c$.

## Casos limites e validade

No limite clássico $\hbar \to 0$, $\sigma_x\sigma_p \ge 0$ permite pontos simultâneos bem definidos no espaço de fases. Para uma onda plana deslocalizada ($\sigma_x \to \infty$), $\sigma_p \to 0$. Eixos ortogonais se desacoplam completamente: $\sigma_x \sigma_{p_y}$ não tem piso não nulo porque $[\hat{x}, \hat{p}_y] = 0$.

### Erro comum

Um equívoco persistente afirma que a incerteza proíbe medir $x$ com precisão em uma única partícula ou que ela decorre apenas de perturbações desajeitadas do aparato. Qualquer medição única de $x$ pode ser arbitrariamente precisa; a lei restringe a dispersão estatística $\sigma_p \ge \hbar/(2\sigma_x)$ de um conjunto preparado com largura $\sigma_x$.

## Conceitos relacionados

Esta aula se baseia em Pacotes de onda gaussianos e dispersão e em Variância. Ela leva diretamente a Comutadores e incerteza generalizada.
