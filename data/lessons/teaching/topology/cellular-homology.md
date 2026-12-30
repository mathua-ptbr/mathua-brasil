# Homologia Celular

A homologia celular conta buracos construindo um espaço a partir de bolas e fazendo álgebra
linear sobre como elas se colam. Um **complexo CW** é montado indutivamente: comece
com 0-células (pontos), cole 1-células (intervalos) colando as extremidades ao
0-esqueleto, cole 2-células (discos) ao longo de laços no 1-esqueleto, e assim por diante.
Esferas, toros, espaços projetivos e a maioria dos espaços na prática admitem pequenas estruturas CW.

## O Complexo de Cadeias Celular

Seja \(C_n(X)\) o grupo abeliano livre sobre as \(n\)-células de \(X\). A
**fronteira celular** \(d_n: C_n \to C_{n-1}\) registra, para cada \(n\)-célula,
o grau com que sua aplicação de colagem envolve cada \((n-1)\)-célula. Essas aplicações
satisfazem \(d_{n-1} \circ d_n = 0\), formando um complexo de cadeias
\(\dots \to C_2 \xrightarrow{d_2} C_1 \xrightarrow{d_1} C_0 \to 0\).

## Ciclos Módulo Fronteiras

A homologia celular é \(H_n(X) = \ker d_n / \operatorname{im} d_{n+1}\): ciclos
módulo fronteiras. Uma classe sobrevive exatamente quando envolve um buraco que nenhuma célula
de dimensão superior preenche. Como \(d^2 = 0\) é automático, calcular homologia é a forma
normal de Smith sobre matrizes inteiras, e é por isso que esta é a versão computável
da teoria.

## Exemplos de Cálculo

A \(n\)-esfera \(S^n\) tem uma 0-célula e uma \(n\)-célula com aplicação de colagem
constante (grau 0), então \(H_n(S^n) \cong \mathbb{Z}\) e todos os outros
grupos reduzidos se anulam: um buraco \(n\)-dimensional, nada mais.

O toro \(T\) tem uma 0-célula, duas 1-células \(a, b\), e uma 2-célula colada
ao longo do comutador \(aba^{-1}b^{-1}\). Abelianizar elimina o comutador, então
\(d_2 = 0\) e \(H_1(T) \cong \mathbb{Z} \oplus \mathbb{Z}\),
\(H_2(T) \cong \mathbb{Z}\): dois laços independentes e uma cavidade fechada. A
garrafa de Klein difere por um sinal na palavra de colagem, dando
\(H_1 \cong \mathbb{Z} \oplus \mathbb{Z}/2\): a torção registra o giro.
