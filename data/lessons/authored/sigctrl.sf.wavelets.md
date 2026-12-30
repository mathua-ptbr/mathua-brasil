# Bancos de filtros de Haar e wavelets multirresolução

A análise de wavelets decompõe um sinal em funções de base escalonadas e transladadas que localizam tanto o tempo quanto a escala. A wavelet de Haar é o exemplo ortonormal mais simples, construída a partir de um filtro de média de dois coeficientes e um filtro de diferença de dois coeficientes. O encadeamento do ramo passa-baixa produz um banco de filtros multirresolução que preserva a energia total.

## Definição

A função de escala e a wavelet de Haar ortonormais sobre um par de amostras são representadas pelos coeficientes passa-baixa $[1/\sqrt2,1/\sqrt2]$ e pelos coeficientes passa-alta $[1/\sqrt2,-1/\sqrt2]$. Para um par de amostras $x[0],x[1]$, o coeficiente de aproximação de nível um é $a=(x[0]+x[1])/\sqrt2$ e o coeficiente de detalhe é $d=(x[0]-x[1])/\sqrt2$. Para um sinal de quatro amostras, os dois coeficientes de detalhe são $d_0=(x[0]-x[1])/\sqrt2$ e $d_1=(x[2]-x[3])/\sqrt2$. A ortogonalidade fornece a identidade de energia $\sum_n x[n]^2=\sum a_k^2+\sum d_k^2$. Repetir a decomposição sobre a sequência de aproximação produz uma pirâmide multirresolução.

## Coeficientes de aproximação de Haar

O ramo de aproximação calcula a média de amostras adjacentes com normalização $1/\sqrt2$. Para um par $[a,b]$, o coeficiente de aproximação é $(a+b)/\sqrt2$. Amostras iguais reduzem-se a $\sqrt2$ vezes o seu valor comum, enquanto amostras opostas se cancelam para zero. Esse ramo captura a média local de baixa frequência e alimenta a próxima escala de decomposição.

## Coeficientes de detalhe de Haar

O ramo de detalhe subtrai amostras adjacentes com normalização $1/\sqrt2$: $d=(a-b)/\sqrt2$. Amostras iguais dão detalhe zero, detectando que o par é localmente constante. Amostras opostas dão a maior magnitude, detectando um salto. O coeficiente de detalhe mede a variação local na escala de duas amostras e é o companheiro de alta frequência do ramo de aproximação.

## Conservação de energia da sub-banda de detalhe

Para quatro amostras, aplicar o par ortogonal de Haar a cada par adjacente produz dois coeficientes de detalhe e dois coeficientes de aproximação. A norma quadrática total é preservada porque a matriz da transformação é ortogonal. A energia apenas na sub-banda de detalhe de primeiro nível é $[(x[0]-x[1])^2+(x[2]-x[3])^2]/2$. Pares constantes contribuem com energia de detalhe nula, enquanto a energia total é dividida entre as sub-bandas de aproximação e de detalhe.

## Dedução

A matriz de análise de Haar dois por dois $\frac{1}{\sqrt2}\begin{pmatrix}1&1\\1&-1\end{pmatrix}$ é simétrica e satisfaz $H^TH=I$, logo é ortogonal. Multiplicando por $x=[a,b]^T$ obtém-se a aproximação $(a+b)/\sqrt2$ e o detalhe $(a-b)/\sqrt2$, e a preservação da norma decorre de $x^TH^THx=x^Tx$. Aplicar a mesma matriz em blocos a quatro amostras fornece dois coeficientes de detalhe e dois coeficientes de aproximação, e fatorar a energia de detalhe resulta na metade da soma dos quadrados das diferenças. Recursar sobre o ramo de aproximação repete essa divisão ortogonal em escalas mais grosseiras.

## Exemplo resolvido

Para o par $[5,1]$, o coeficiente de aproximação é $(5+1)/\sqrt2=6/\sqrt2\approx4,24$ e o coeficiente de detalhe é $(5-1)/\sqrt2=4/\sqrt2\approx2,83$. Para as quatro amostras $[3,1,2,4]$, a energia de detalhe é $((3-1)^2+(2-4)^2)/2=(4+4)/2=4,00$. Os dois coeficientes de aproximação são $2\sqrt2$ e $3\sqrt2$, cuja soma dos quadrados é $8+18=26$, enquanto a energia original é $9+1+4+16=30$ e $26+4=30$, confirmando a conservação de energia.

## Contraexemplo

Usar somas e diferenças de Haar não normalizadas $[a+b,a-b]$ em vez dos coeficientes ortonormais altera a energia. Para $[3,1]$, a transformação não normalizada é $[4,2]$ com norma quadrática 20, enquanto a norma quadrática original é 10. O erro de fator dois mostra que a normalização $1/\sqrt2$ é necessária para a identidade de energia do tipo Parseval; sem ela, os limiares aplicados aos coeficientes de detalhe não correspondem à energia na escala de amostra original.

### Erro comum

Um erro frequente é esquecer o fator $1/\sqrt2$, o que torna os coeficientes maiores por $\sqrt2$ e as energias maiores por dois. Outro é supor que a sub-banda de detalhe carrega toda a energia do sinal; em cada nível a energia se divide entre aproximação e detalhe. Por fim, a wavelet de Haar é descontínua e tem decaimento de frequência ruim em comparação com wavelets mais suaves, de modo que sua localização em frequência é grosseira para um número fixo de momentos nulos.

## Conceitos relacionados

Esta aula se apoia em Transformada de Fourier de janela curta e resolução tempo-frequência e em Conservação de energia de Parseval e Plancherel. Ela prepara Decimação, interpolação e reamostragem polifásica.
