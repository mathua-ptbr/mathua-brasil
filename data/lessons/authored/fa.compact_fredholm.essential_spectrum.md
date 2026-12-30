# Espectro essencial

O espectro essencial registra a parte do espectro estável sob perturbações compactas. Para operadores limitados em espaços de Hilbert, é o complemento do domínio de Fredholm e, para operadores normais ou autoadjuntos, é detectado por sequências de Weyl de vetores ortonormais.

## Espectro essencial via sequências de Weyl

Seja $H$ um espaço de Hilbert e $T\in B(H)$. Para $T$ autoadjunto ou normal, um escalar $\lambda$ pertence ao espectro essencial $\sigma_{\mathrm{ess}}(T)$ se, e somente se, existe uma sequência de Weyl: uma sequência $(x_n)$ em $H$ com $\|x_n\|=1$, $x_n\rightharpoonup0$ fracamente e $\|(T-\lambda I)x_n\|\to0$. Para um operador limitado geral, define-se o espectro essencial como o complemento do domínio de Fredholm, $\sigma_{\mathrm{ess}}(T)=\{\lambda\in\mathbb{C}:T-\lambda I\text{ não é Fredholm}\}$; para operadores normais e autoadjuntos, as duas descrições coincidem.

## Teorema

O espectro essencial é invariante sob perturbações compactas: $\sigma_{\mathrm{ess}}(T+K)=\sigma_{\mathrm{ess}}(T)$ para todo $K$ compacto.

### Esboço da demonstração

**Esboço da demonstração:** O teorema de Atkinson torna a propriedade de Fredholm equivalente à invertibilidade na álgebra de Calkin $B(H)/K(H)$, de modo que adicionar um operador compacto não altera a classe lateral de $T-\lambda I$ módulo os compactos. A descrição por sequências de Weyl segue tomando vetores ortonormais no subespaço espectral de dimensão infinita ou não fechado detectado pela não Fredholmidade.

## Construindo sequências de Weyl para operadores diagonais quase constantes

Em $\ell^2$, seja $A$ diagonal com entradas $a+c/n$, onde $c>0$. O operador diagonal com entradas $c/n$ é compacto e é uma perturbação compacta de zero, logo $A$ difere de $aI$ por um operador compacto. Portanto, $\sigma_{\mathrm{ess}}(A)=\{a\}$. Uma sequência de Weyl explícita é $e_n$: tem norma 1, converge fracamente para 0 e satisfaz $\|(A-aI)e_n\|=c/n\to0$.

## Exemplo resolvido

Para tornar esse erro no máximo $1/m$, é preciso $c/n\le1/m$, o que é equivalente a $n\ge cm$; o menor índice inteiro é $cm$. Com $c=9$ e $m=6$, o menor índice é 54. Isso torna quantitativa a intuição de perturbação compacta e mostra como a sequência de Weyl escapa para o infinito.

## Espectros essenciais de deslocamentos e autovalores de multiplicidade infinita

O deslocamento unilateral $S$ em $\ell^2$ tem espectro essencial o círculo unitário $\{\zeta:|\zeta|=1\}$. O deslocamento escalonado $rS$ tem espectro essencial o círculo de raio $r$, de modo que, para um ponto real $k>r$, a distância até esse círculo é $k-r$; com $r=8$ e $k=21$, a distância é 13. Por outro lado, se um operador diagonal tem o valor $a/k$ repetido infinitas vezes para todo $k\ge1$, então cada $a/k$ é um autovalor de multiplicidade infinita e, portanto, pertence ao espectro essencial, juntamente com o ponto de acumulação 0. Os pontos desse espectro essencial que são pelo menos $1/d$ satisfazem $a/k\ge1/d$, isto é, $k\le ad$; com $a=7$ e $d=4$, há 28 tais pontos. Multiplicidade infinita promove um autovalor ao espectro essencial, enquanto autovalores isolados de multiplicidade finita permanecem fora dele.

## Contraexemplo

O operador diagonal compacto $K=\operatorname{diag}(1/n)$ em $\ell^2$ tem espectro $\{0\}\cup\{1/n:n\ge1\}$. Cada $1/n$ não nulo é um autovalor isolado de multiplicidade um, logo $K-\lambda I$ é Fredholm nesses pontos e eles não estão no espectro essencial. O espectro essencial de $K$ é apenas $\{0\}$. Isso refuta a afirmação de que o espectro essencial é sempre igual ao espectro; perturbações compactas removem autovalores isolados de multiplicidade finita do espectro essencial.

### Erro comum

Esquecer que o espectro essencial diz respeito à Fredholmidade ou à multiplicidade infinita, e não a todo autovalor, ou supor que ele muda sob uma perturbação compacta. Além disso, no critério da sequência de Weyl, é preciso $x_n\rightharpoonup0$ fracamente, e não apenas $\|x_n\|=1$ e $\|(T-\lambda)x_n\|\to0$; sem a convergência fraca, autovetores comuns também seriam detectados.

## Conceitos relacionados

Esta aula se baseia na teoria de Riesz-Schauder, em operadores de Fredholm e em perturbações compactas. Ela prepara o índice de Fredholm e a teoria espectral de perturbações e de operadores de Schrödinger.
