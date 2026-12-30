# Partícula carregada em um campo magnético e níveis de Landau

Classicamente, uma carga $q$ de massa $m$ em um campo magnético uniforme $\mathbf{B} = B\hat{\mathbf{z}}$ executa órbitas circulares de cíclotron com frequência $\omega_c = |q|B/m$ e energia contínua arbitrária. Em 1930, Lev Landau resolveu o hamiltoniano quântico com acoplamento mínimo $\hat{H} = (\hat{\mathbf{p}} - q\mathbf{A})^2/(2m)$ e descobriu que o movimento transversal se quantiza em uma escada de oscilador harmônico $E_n = (n + \frac{1}{2})\hbar\omega_c$ ($n = 0, 1, 2, \dots$) com degenerescência macroscópica igual ao fluxo magnético dividido pelo quantum de fluxo $\Phi_0 = h/|q|$. A quantização de Landau impulsiona os efeitos Hall quântico inteiro e fracionário.

## Acoplamento mínimo e gauge de Landau mapeado no oscilador harmônico quântico

No gauge de Landau $\mathbf{A} = (0, Bx, 0)$, a invariância por translação em $y$ e $z$ conserva $p_y = \hbar k_y$ e $p_z = \hbar k_z$. Separando $\psi = e^{i(k_y y + k_z z)}\chi(x)$, o movimento em $x$ se torna um oscilador harmônico unidimensional de frequência $\omega_c = |q|B/m$ centrado no centro-guia $x_0 = \hbar k_y/(qB)$.

## Energias dos níveis de Landau e comprimento magnético

Resolvendo o oscilador deslocado, obtém-se $E(n, k_z) = (n + \frac{1}{2})\hbar\omega_c + \hbar^2 k_z^2/(2m)$ ($n = 0, 1, 2, \dots$). Em um gás bidimensional de elétrons ($k_z$ congelado), os níveis discretos $E_n = (n + \frac{1}{2})\hbar\omega_c$ carregam o comprimento magnético característico $\ell_B = \sqrt{\hbar/(|q|B)}$.

## Quantum de fluxo e degenerescência macroscópica de Landau

Impor $0 \le x_0 \le L_x$ com espaçamento periódico $\Delta k_y = 2\pi/L_y$ fornece a degenerescência $g = |q|B L_x L_y/h = \Phi/\Phi_0$ por estado de spin, em que $\Phi = B A$ é o fluxo magnético total e $\Phi_0 = h/|q| \approx 4{,}136 \times 10^{-15}\,\mathrm{T\cdot m^2}$ é o quantum de fluxo.

## Definição

Para massa $m > 0$ ($\mathrm{kg}$), carga $q$ ($\mathrm{C}$) e campo uniforme $B > 0$ ($\mathrm{T}$) sobre uma área $A = L_x L_y$ ($\mathrm{m^2}$):
$$\omega_c = \frac{|q|B}{m}, \qquad \ell_B = \sqrt{\frac{\hbar}{|q|B}}, \qquad \Phi_0 = \frac{h}{|q|},$$
$$E_n = \left(n + \frac{1}{2}\right)\hbar\omega_c \quad (n \in \mathbb{Z}_{\ge 0}), \qquad g = \frac{B A}{\Phi_0}, \qquad n_{\text{2D}} = \frac{g}{A} = \frac{|q|B}{h} = \frac{1}{2\pi\ell_B^2}.$$

## Dedução

Em 2D com o gauge de Landau $\mathbf{A} = (0, Bx, 0)$, $\hat{H} = \frac{\hat{p}_x^2}{2m} + \frac{(\hat{p}_y - q B \hat{x})^2}{2m}$. Substituindo $\psi = e^{i k_y y}\chi(x)$, obtém-se
$$\left[\frac{\hat{p}_x^2}{2m} + \frac{1}{2}m\omega_c^2\left(x - \frac{\hbar k_y}{qB}\right)^2\right]\chi(x) = E\chi(x),$$
um oscilador harmônico quântico exato de frequência $\omega_c = |q|B/m$, fixando $E_n = (n + \frac{1}{2})\hbar\omega_c$ independentemente de $k_y$. Restringir $0 \le x_0 \le L_x$ limita $|k_y| \le |q|B L_x/\hbar$; dividindo por $\Delta k_y = 2\pi/L_y$, obtém-se $g = |q|B L_x L_y/(2\pi\hbar) = BA/\Phi_0$.

## Exemplo resolvido

Em um gás bidimensional de elétrons com $\hbar\omega_c = 8{,}0\,\mathrm{meV}$ e fluxo $\Phi = 500\,\Phi_0$ contendo $N_e = 1500$ elétrons com spin polarizado, determine $E_3$, a degenerescência de um único nível $g$, o fator de preenchimento $\nu$ e a condutância de Hall $\sigma_{xy}$.

1. Nível $n = 3$: $E_3 = (3 + 0{,}5)(8{,}0\,\mathrm{meV}) = 28{,}0\,\mathrm{meV}$. Verificação de unidade: $\mathrm{meV}$.
2. Degenerescência $g = \Phi/\Phi_0 = 500$; fator de preenchimento $\nu = N_e/g = 1500/500 = 3$, resultando em $\sigma_{xy} = 3\,e^2/h$.

## Casos limites e validade

Quando $B \to 0$, $\hbar\omega_c \to 0$ e $\ell_B \to \infty$ recuperam a densidade de estados contínua do elétron livre 2D $g/(A\,\hbar\omega_c) = m/(2\pi\hbar^2)$ (independente de $B$). O spin do elétron adiciona a separação de Zeeman $\pm\frac{1}{2}g_s\mu_B B$; desordem moderada alarga os picos de Landau em estados localizados que criam platôs de Hall quantizados robustos.

### Erro comum

Os estudantes frequentemente confundem o momento canônico $\hat{\mathbf{p}} = -i\hbar\nabla$ com o momento cinético invariante de gauge $\hat{\boldsymbol{\pi}} = \hat{\mathbf{p}} - q\mathbf{A}$, ou supõem que $E_n$ depende do gauge escolhido. Mudar o gauge altera $\psi$ por uma fase local, mas deixa $E_n$ e $g = BA/\Phi_0$ estritamente invariantes.

## Conceitos relacionados

Esta aula se baseia em Operadores de criação e aniquilação (escada) e Potencial vetor magnético e gauge de Coulomb.
