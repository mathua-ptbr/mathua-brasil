# Spin meio do elétron e matrizes de Pauli

Em 1922, Otto Stern e Walther Gerlach separaram um feixe de átomos de prata em dois pontos discretos num campo magnético não homogêneo, e em 1925 Goudsmit e Uhlenbeck explicaram os dubletos anômalos de Zeeman por meio do spin intrínseco do elétron $s = \frac{1}{2}$. Em vez de um giro clássico de uma esfera carregada, o spin vive num espaço interno bidimensional $\mathbb{C}^2$ governado pelas matrizes de Pauli $2\times 2$ $\sigma_x, \sigma_y, \sigma_z$. Juntamente com a matriz identidade, elas geram todo observável de um único qubit e geram todas as rotações espinoriais de $SU(2)$.

## Operadores de spin-1/2 e álgebra das matrizes de Pauli

Com $\hat{\mathbf{S}} = \frac{\hbar}{2}\boldsymbol{\sigma}$, as matrizes de Pauli hermitianas, unitárias e de traço nulo $\sigma_x, \sigma_y, \sigma_z$ obedecem a $\sigma_i\sigma_j = \delta_{ij}I + i\epsilon_{ijk}\sigma_k$ e $[\hat{S}_i, \hat{S}_j] = i\hbar\epsilon_{ijk}\hat{S}_k$.

## Autoestados ao longo de direções arbitrárias e esfera de Bloch

Todo spin direcional $\hat{S}_{\hat{n}} = \frac{\hbar}{2}(\hat{\mathbf{n}}\cdot\boldsymbol{\sigma})$ tem autovalores $\pm\frac{\hbar}{2}$, pois $(\hat{\mathbf{n}}\cdot\boldsymbol{\sigma})^2 = I$. O estado normalizado $|\chi\rangle = \cos(\theta/2)|\uparrow\rangle + e^{i\phi}\sin(\theta/2)|\downarrow\rangle$ aponta ao longo do vetor de Bloch $\hat{\mathbf{n}} = (\sin\theta\cos\phi, \sin\theta\sin\phi, \cos\theta)$.

## Valores esperados de spin-1/2 e rotações $SU(2)$

Girar um espinor de $\alpha$ em torno de $\hat{\mathbf{n}}$ age por meio de $\hat{U}_{\hat{n}}(\alpha) = \cos(\frac{\alpha}{2})I - i\sin(\frac{\alpha}{2})(\hat{\mathbf{n}}\cdot\boldsymbol{\sigma})$. Uma rotação de $2\pi$ leva $|\chi\rangle \to -|\chi\rangle$; uma rotação de $4\pi$ restaura $+1$.

## Definição

Em $\{|\uparrow\rangle = \binom{1}{0}, |\downarrow\rangle = \binom{0}{1}\}$, $\hat{S}_i = \frac{\hbar}{2}\sigma_i$ ($\mathrm{J\cdot s}$) e $\hat{S}^2 = \frac{3}{4}\hbar^2 I$ usam
$$\sigma_x = \begin{pmatrix} 0 & 1 \\ 1 & 0 \end{pmatrix}, \quad \sigma_y = \begin{pmatrix} 0 & -i \\ i & 0 \end{pmatrix}, \quad \sigma_z = \begin{pmatrix} 1 & 0 \\ 0 & -1 \end{pmatrix}, \qquad \sigma_i\sigma_j = \delta_{ij}I + i\epsilon_{ijk}\sigma_k.$$
Para $\binom{a}{b}$ normalizado: $\langle\sigma_x\rangle = 2\mathrm{Re}(a^*b)$, $\langle\sigma_y\rangle = 2\mathrm{Im}(a^*b)$ e $\langle\sigma_z\rangle = |a|^2 - |b|^2$.

## Dedução

Expandindo $(\mathbf{a}\cdot\boldsymbol{\sigma})(\mathbf{b}\cdot\boldsymbol{\sigma}) = \sum a_i b_j(\delta_{ij}I + i\epsilon_{ijk}\sigma_k) = (\mathbf{a}\cdot\mathbf{b})I + i(\mathbf{a}\times\mathbf{b})\cdot\boldsymbol{\sigma}$ obtém-se $(\hat{\mathbf{n}}\cdot\boldsymbol{\sigma})^2 = I$. Separando as potências pares e ímpares de $\exp(-i\frac{\alpha}{2}\hat{\mathbf{n}}\cdot\boldsymbol{\sigma})$ chega-se a $\cos(\frac{\alpha}{2})I - i\sin(\frac{\alpha}{2})(\hat{\mathbf{n}}\cdot\boldsymbol{\sigma})$.

## Exemplo resolvido

Para $|\chi\rangle = \frac{1}{5}\binom{3}{4i}$, encontre $P(\pm\hbar/2)$ para $\hat{S}_z$, $\langle\boldsymbol{\sigma}\rangle$ e $|\langle\boldsymbol{\sigma}\rangle|$.

1. $P(+\hbar/2) = 9/25 = 0,36$ e $P(-\hbar/2) = 16/25 = 0,64$.
2. $a^* b = \frac{12}{25}i \implies \langle\sigma_x\rangle = 0$, $\langle\sigma_y\rangle = 0,96$ e $\langle\sigma_z\rangle = -0,28$, verificando $\sqrt{0^2 + 0,96^2 + 0,28^2} = 1$.

## Casos limites e validade

Todo estado puro de spin-1/2 está sobre a esfera de Bloch ($|\langle\boldsymbol{\sigma}\rangle| = 1$), enquanto ensembles térmicos mistos ficam no interior ($|\mathbf{P}| < 1$). Observe que $\sqrt{\langle\hat{S}^2\rangle} = \frac{\sqrt{3}}{2}\hbar > \frac{1}{2}\hbar$. Spins mais altos ($s \ge 1$) exigem matrizes $(2s + 1)\times(2s + 1)$ nas quais $S_i^2 \not\propto I$.

### Erro comum

Os estudantes frequentemente omitem o $\frac{1}{2}$ em $\hat{S}_i = \frac{\hbar}{2}\sigma_i$ (reportando autovalores $\pm\hbar$ em vez de $\pm\hbar/2$) ou confundem $|\langle\mathbf{S}\rangle| = \frac{\hbar}{2}$ com o comprimento total do spin $\sqrt{\langle\hat{S}^2\rangle} = \frac{\sqrt{3}}{2}\hbar$.

## Conceitos relacionados

Esta aula se apoia na álgebra do momento angular orbital. Ela leva diretamente à quantização de Stern-Gerlach e à medição sequencial, à adição de momento angular e à série de Clebsch-Gordan e à cobertura dupla $SU(2)$ de $SO(3)$ e às representações espinoriais.
