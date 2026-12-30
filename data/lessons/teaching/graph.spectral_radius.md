# O raio espectral

**Raio espectral:** O raio espectral de um grafo é o maior valor absoluto de um autovalor de sua matriz de adjacência. Para um grafo conexo, este é o próprio maior autovalor.

## O maior autovalor

O raio espectral $\rho$ é pelo menos o grau médio e no máximo o grau máximo, pelo teorema de Perron-Frobenius para matrizes não negativas. Quando o grafo é conexo, o autovetor associado a $\rho$ pode ser escolhido com todas as entradas positivas, e $\rho$ é um autovalor simples. O raio espectral, portanto, mede o crescimento de longo prazo dos passeios: o número de passeios de comprimento $k$ cresce como $\rho^k$.

## Resolvido: grafos regulares

Um grafo $d$-regular tem o vetor de todos os uns como autovetor com autovalor $d$, e todo outro autovalor tem valor absoluto no máximo $d$, de modo que o raio espectral é exatamente $d$. Isso resolve muitas famílias de uma só vez: $K_n$ é $(n-1)$-regular com raio espectral $n - 1$, todo ciclo $C_n$ é 2-regular com raio espectral dois, e o grafo de Petersen é 3-regular com raio espectral três. O grafo bipartido completo $K_{4,4}$ é 4-regular, então seu raio espectral é quatro.

## Perron-Frobenius e cotas

A igualdade em $\rho \ge$ grau médio vale precisamente para uma componente regular, e $\rho = $ grau máximo vale precisamente quando a componente com o grau máximo é regular. O raio espectral controla a mistura e a expansão: uma diferença pequena entre $\rho$ e o segundo autovalor significa um grafo bem misturado, e este é o análogo, para a matriz de adjacência, da conectividade algébrica do laplaciano.
