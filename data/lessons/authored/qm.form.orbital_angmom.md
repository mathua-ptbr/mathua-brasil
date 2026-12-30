# Álgebra do momento angular orbital

A invariância rotacional em três dimensões conserva o momento angular em átomos, núcleos e moléculas em rotação. Promover $\mathbf{L} = \mathbf{r}\times\mathbf{p}$ a $\hat{\mathbf{L}} = \hat{\mathbf{r}}\times(-i\hbar\nabla)$ gera a álgebra não abeliana $[\hat{L}_x, \hat{L}_y] = i\hbar\hat{L}_z$ (cíclica). Como componentes distintas não comutam, apenas $\hat{L}^2$ e UMA componente (convencionalmente $\hat{L}_z$) compartilham autoestados simultâneos $|\ell, m\rangle$, cujos autovalores discretos $\ell(\ell + 1)\hbar^2$ e $m\hbar$ surgem puramente da álgebra dos operadores escada.

## Relações de comutação fundamentais e compatibilidade

De $[\hat{r}_j, \hat{p}_k] = i\hbar\delta_{jk}$ seguem $[\hat{L}_i, \hat{L}_j] = i\hbar\epsilon_{ijk}\hat{L}_k$ e $[\hat{L}^2, \hat{L}_i] = 0$ para $\hat{L}^2 = \hat{L}_x^2 + \hat{L}_y^2 + \hat{L}_z^2$. Portanto, $\hat{L}^2$ e $\hat{L}_z$ são observáveis compatíveis que compartilham a base de autoestados $|\ell, m\rangle$.

## Operadores escada e espectro quantizado

Definindo $\hat{L}_\pm = \hat{L}_x \pm i\hat{L}_y$, obtém-se $[\hat{L}_z, \hat{L}_\pm] = \pm\hbar\hat{L}_\pm$ e $\hat{L}^2 = \hat{L}_\mp\hat{L}_\pm + \hat{L}_z^2 \pm \hbar\hat{L}_z$. A terminação da escada fixa $\hat{L}^2|\ell, m\rangle = \ell(\ell + 1)\hbar^2|\ell, m\rangle$ e $\hat{L}_z|\ell, m\rangle = m\hbar|\ell, m\rangle$ para $\ell = 0, 1, 2, \dots$ inteiro e $2\ell + 1$ valores $m = -\ell, \dots, +\ell$.

## Geometria do cone vetorial e flutuações transversais

O módulo $|\mathbf{L}| = \hbar\sqrt{\ell(\ell + 1)} > \ell\hbar$ ($\ell \ge 1$) impede o alinhamento exato com o eixo $z$, estabelecendo o ângulo mínimo do cone $\cos\theta_{\min} = \ell/\sqrt{\ell(\ell + 1)}$. Por simetria axial, $\langle L_x\rangle = \langle L_y\rangle = 0$ e $\langle L_x^2\rangle = \langle L_y^2\rangle = \frac{1}{2}[\ell(\ell + 1) - m^2]\hbar^2$.

## Definição

Com $\hat{\mathbf{L}} = \hat{\mathbf{r}}\times\hat{\mathbf{p}}$ ($\mathrm{J\cdot s}$, dimensão $M L^2 T^{-1}$) e $\hat{L}_\pm = \hat{L}_x \pm i\hat{L}_y$: $[\hat{L}_x, \hat{L}_y] = i\hbar\hat{L}_z$ (cíclica), $[\hat{L}^2, \hat{L}_i] = 0$ e $[\hat{L}_z, \hat{L}_\pm] = \pm\hbar\hat{L}_\pm$. Na base ortonormal $|\ell, m\rangle$ ($\ell \in \mathbb{Z}_{\ge 0}$, $m \in \{-\ell, \dots, +\ell\}$):
$$\hat{L}^2|\ell, m\rangle = \ell(\ell + 1)\hbar^2|\ell, m\rangle, \qquad \hat{L}_z|\ell, m\rangle = m\hbar|\ell, m\rangle, \qquad \hat{L}_\pm|\ell, m\rangle = \hbar\sqrt{\ell(\ell + 1) - m(m \pm 1)}\,|\ell, m \pm 1\rangle.$$

## Dedução

A positividade de $\hat{L}^2 - \hat{L}_z^2$ limita $m^2 \le \lambda$, forçando o degrau superior $\hat{L}_+|\lambda, \ell\rangle = 0$ e o degrau inferior $\hat{L}_-|\lambda, \ell'\rangle = 0$. Aplicando $\hat{L}^2 = \hat{L}_\mp\hat{L}_\pm + \hat{L}_z^2 \pm \hbar\hat{L}_z$ em ambas as extremidades, obtém-se $\lambda = \ell(\ell + 1) = \ell'(\ell' - 1) \implies \ell' = -\ell$. Alcançar $+\ell$ a partir de $-\ell$ em $N$ passos inteiros fixa $2\ell = N$ (a unicidade espacial restringe o $\ell$ orbital a valores inteiros), e $\|\hat{L}_\pm|\ell, m\rangle\|^2 = [\ell(\ell + 1) - m(m \pm 1)]\hbar^2$.

## Exemplo resolvido

Para $|\ell = 3, m = 1\rangle$, determine $\langle L^2\rangle/\hbar^2$, a degenerescência, $\langle 3, 2|\hat{L}_+|3, 1\rangle/\hbar$ e $\langle L_x^2\rangle/\hbar^2$.

1. $\ell(\ell + 1) = 12$ ($12\hbar^2$); degenerescência $2\ell + 1 = 7$.
2. Fator de subida $\sqrt{12 - 2} = \sqrt{10} \approx 3,162$; variância transversal $\langle L_x^2\rangle/\hbar^2 = \frac{1}{2}(12 - 1) = 5,5$.

## Casos limites e validade

Para $\ell = 0$, $\hat{L}^2 = \hat{L}_i = 0$ (estado $s$ isotrópico). Quando $\ell \to \infty$, $\sqrt{\ell(\ell + 1)}/\ell \to 1$ e $\theta_{\min} \approx 1/\sqrt{\ell} \to 0$ recuperam o alinhamento vetorial clássico. A álgebra abstrata do momento angular admite $j$ semi-inteiro (spin intrínseco), enquanto o momento angular orbital $\hat{\mathbf{r}}\times\hat{\mathbf{p}}$ permite apenas $\ell$ inteiro.

### Erro comum

Os estudantes frequentemente escrevem $\hat{L}^2 = \ell^2\hbar^2$ em vez de $\ell(\ell + 1)\hbar^2$ ou omitem o fator de raiz quadrada do operador escada $\sqrt{\ell(\ell + 1) - m(m \pm 1)}$. Escrever $\ell^2\hbar^2$ viola o princípio da incerteza ao forçar $L_x = L_y = 0$ em $m = \ell \neq 0$.

## Conceitos relacionados

Esta aula se baseia em Comutadores e incerteza generalizada e Torque e momento angular de uma partícula. Ela leva diretamente a Harmônicos esféricos e funções de onda angulares, Spin eletrônico meio-inteiro e matrizes de Pauli e Adição de momento angular e série de Clebsch-Gordan.
