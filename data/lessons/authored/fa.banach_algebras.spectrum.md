# Espectro de um elemento

O espectro de um elemento em uma álgebra de Banach complexa com unidade é o conjunto dos escalares para os quais a subtração de um múltiplo escalar da identidade destrói a invertibilidade. É um conjunto compacto não vazio, e seu tamanho controla potências, resolventes e a transformada de Gelfand.

## Espectro, resolvente e compacidade

Seja $\mathbb{A}$ uma álgebra de Banach complexa com unidade e seja $a\in\mathbb{A}$. O **espectro** é $\sigma(a)=\{\lambda\in\mathbb{C}:\lambda1-a\notin G(\mathbb{A})\}$ e o **conjunto resolvente** é $\rho(a)=\mathbb{C}\setminus\sigma(a)$. Se $|\lambda|>\|a\|$, então $\lambda1-a=\lambda(1-\lambda^{-1}a)$ é invertível pela série de Neumann porque $\|\lambda^{-1}a\|<1$, logo $\sigma(a)\subseteq\{\lambda:|\lambda|\le\|a\|\}$. O conjunto resolvente é aberto, pois $\lambda1-a$ permanece invertível sob pequenas perturbações, então $\sigma(a)$ é fechado e, portanto, compacto. O espectro é não vazio: se fosse vazio, a aplicação resolvente $\lambda\mapsto(\lambda1-a)^{-1}$ seria uma função inteira com valores em espaço de Banach tendendo a 0 no infinito, e o teorema de Liouville forçaria que ela se anulasse, contradizendo a invertibilidade de $\lambda1-a$ para $\lambda$ grande. Assim, $\sigma(a)$ é um subconjunto compacto não vazio do disco de raio $\|a\|$.

## Teorema

Para um polinômio $p(z)=c_0+c_1z+\cdots+c_mz^m$ com coeficientes complexos e $a\in\mathbb{A}$, o teorema do mapeamento espectral afirma que $\sigma(p(a))=p(\sigma(a))=\{p(\lambda):\lambda\in\sigma(a)\}$.

## Teorema do mapeamento espectral

### Esboço da demonstração

**Esboço da demonstração:** fixe $\mu\in\mathbb{C}$ e fatore $p(z)-\mu=c_m\prod_{j=1}^m(z-\lambda_j)$ sobre $\mathbb{C}$. Substituindo $a$, obtém-se $p(a)-\mu1=c_m\prod_{j=1}^m(a-\lambda_j1)$. Todos os fatores pertencem à subálgebra comutativa gerada por $a$ e 1, então o produto é invertível se, e somente se, cada fator é invertível. Em uma álgebra de Banach comutativa com unidade, um produto é invertível se, e somente se, cada fator é invertível. Portanto, $\mu\notin\sigma(p(a))$ se, e somente se, $\lambda_j\notin\sigma(a)$ para todo $j$, o que é equivalente a $\mu=p(\lambda)$ para nenhum $\lambda\in\sigma(a)$.

## Exemplo resolvido

Tomando $p(z)=z^2$, obtém-se $\sigma(a^2)=\{\lambda^2:\lambda\in\sigma(a)\}$; para os autovalores $a=-7$ e $b=-9$, o raio espectral de $A^2$ é $\max(49,81)=81$.

## Exemplos: espectros diagonal, triangular e nilpotente

Se $D=\operatorname{diag}(\lambda_1,\dots,\lambda_n)$ é diagonal, então $\lambda1-D$ é invertível exatamente quando toda entrada diagonal é não nula, logo $\sigma(D)=\{\lambda_1,\dots,\lambda_n\}$ como conjunto. Contar as entradas diagonais distintas, portanto, conta os pontos do espectro: as entradas diagonais $a=2$, $b=5$, $c=2$ fornecem o espectro de dois pontos $\{2,5\}$. Uma matriz triangular superior tem o mesmo espectro que sua diagonal, pois o determinante de $\lambda1-A$ é o produto dos $\lambda-a_{ii}$ e a inversa pode ser calculada por substituição regressiva. De modo mais geral, se $N$ é nilpotente com $N^m=0$, então para $\lambda\ne0$ a identidade $(\lambda1-N)^{-1}=\lambda^{-1}\sum_{k=0}^{m-1}(\lambda^{-1}N)^k$ mostra que $\lambda\notin\sigma(N)$, enquanto $0\in\sigma(N)$ porque $N$ não é invertível. Logo, $\sigma(N)=\{0\}$ ainda que $\|N\|$ possa ser grande.

## Contraexemplo

Em $\mathbb{R}^2$, a matriz de rotação $R=\begin{pmatrix}0&-1\\1&0\end{pmatrix}$ tem polinômio característico $\lambda^2+1$, logo não tem autovalores reais e o espectro real seria vazio. Sobre $\mathbb{C}$, seu espectro é $\{i,-i\}$, que é não vazio, como prevê o teorema para álgebras de Banach complexas. Isso mostra por que o teorema do espectro não vazio precisa do corpo complexo ou da complexificação.

### Erro comum

O erro de igualar o espectro ao conjunto dos autovalores. Em dimensão infinita, o deslocamento unilateral tem espectro igual ao disco unitário fechado, mas não possui autovalor algum. Em dimensão finita, todo ponto do espectro é um autovalor, mas a definição geral usa a invertibilidade de $\lambda1-a$ em vez de resolver $(\lambda1-a)x=0$.

## Conceitos relacionados

Esta aula se baseia em Álgebras de Banach e Grupo invertível de uma álgebra de Banach. Ela prepara Conjunto resolvente e resolvente, Fórmula do raio espectral e Cálculo funcional holomorfo.
