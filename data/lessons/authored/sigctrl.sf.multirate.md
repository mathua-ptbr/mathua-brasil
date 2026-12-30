# Decimação, interpolação e reamostragem polifásica

O processamento de sinais multitaxa altera a taxa de amostragem por fatores inteiros ou racionais. A decimação reduz a taxa mantendo cada $M$-ésima amostra após a filtragem passa-baixa, enquanto a interpolação aumenta a taxa por inserção de zeros seguida de filtragem passa-baixa. A decomposição polifásica reorganiza as operações de filtragem de modo que cada amostra de saída exige apenas o trabalho de um ramo.

## Definição

A subamostragem por um inteiro $M$ mapeia $x[n]$ em $y[n]=x[Mn]$ e reduz a taxa de amostragem de $f_s$ para $f_s/M$. A decimação é a subamostragem precedida por um filtro passa-baixa antialias com frequência de corte abaixo de $f_s/(2M)$. A sobreamostragem por um inteiro $L$ insere $L-1$ zeros entre as amostras e eleva a taxa para $Lf_s$; a interpolação acrescenta um filtro passa-baixa de imagens com frequência de corte abaixo de $f_s/2$ para preencher suavemente os zeros inseridos. A reamostragem racional por $L/M$ encadeia sobreamostragem e subamostragem com filtros apropriados. Para um filtro FIR de comprimento $N$ divisível por $M$, a decimação polifásica usa $N/M$ multiplicações por amostra de saída.

## Taxa de decimação e subamostragem

A subamostragem por $M$ mantém as amostras nos índices $0,M,2M,\dots$ e produz uma nova taxa de amostragem $f_s/M$. A nova frequência de Nyquist é $f_s/(2M)$, de modo que qualquer conteúdo de entrada acima desse limite sofreria aliasing durante a subamostragem. Um filtro antialias colocado antes do subamostrador deve suprimir frequências acima de $f_s/(2M)$; o decimador ideal inclui esse filtro por definição.

## Taxa de interpolação e sobreamostragem

A sobreamostragem por $L$ insere zeros entre as amostras originais e eleva a taxa de amostragem para $Lf_s$. No domínio da frequência, o espectro original se repete $L$ vezes, criando imagens acima da frequência de Nyquist original. Um filtro de interpolação passa-baixa remove essas imagens e suaviza a sequência. A taxa de saída final é $L$ vezes a taxa de entrada, independentemente do comprimento do filtro.

## Custo da implementação polifásica

Na decimação polifásica, os $N$ coeficientes do filtro são particionados pelo índice módulo $M$ em $M$ filtros de ramo mais curtos, de comprimento $N/M$. Como apenas uma amostra de entrada por saída é deslocada para cada ramo, por vez, cada saída exige apenas $N/M$ multiplicações em vez de $N$. Por exemplo, um filtro de comprimento 48 com fator de decimação 6 usa oito multiplicações por amostra de saída. A decomposição polifásica não altera a função de transferência de entrada-saída; ela altera a ordem da filtragem e da subamostragem usando as identidades nobres.

## Dedução

A subamostragem mantém a subsequência nos múltiplos de $M$, o que estica sua DTFT em frequência por um fator $M$ e comprime a banda base; sem pré-filtragem, frequências separadas por múltiplos da nova taxa se dobram umas sobre as outras. A sobreamostragem insere zeros e comprime a DTFT original pelo fator $M=L$, repetindo-a em múltiplos da frequência de Nyquist original. A identidade polifásica decorre de escrever $H(z)=\sum_{k=0}^{M-1}z^{-k}E_k(z^M)$ e mover o fator de subamostragem para dentro de cada ramo, de modo que o ramo $k$ processa uma fase da entrada e apenas $N/M$ multiplicações são necessárias por saída.

## Exemplo resolvido

Um sinal amostrado a 2400 Hz, decimado por $M=6$, tem taxa de saída $2400/6=400$ Hz. Um sinal de 400 Hz sobreamostrado por $L=5$ tem taxa de saída $400\times5=2000$ Hz. Um filtro FIR de comprimento 48 implementado como decimador polifásico com $M=6$ usa $48/6=8$ multiplicações por amostra de saída.

## Contraexemplo

Suponha que um tom de 600 Hz seja amostrado a 1000 Hz e então subamostrado mantendo cada segunda amostra sem um filtro antialias. A nova taxa é 500 Hz com frequência de Nyquist de 250 Hz, e as amostras mantidas obedecem a $\cos(2\pi\cdot600\cdot2n/1000)=\cos(2\pi\cdot1.2n)=\cos(2\pi\cdot0.2n)$, o que se parece com um tom de 100 Hz. O conteúdo original de 600 Hz sofre aliasing para uma frequência baixa fictícia porque o filtro antialias foi omitido.

### Erro comum

Os erros mais comuns são decimar antes da filtragem antialias, interpolar sem um filtro de imagens e multiplicar em vez de dividir a taxa de amostragem ao decimar. Outro erro é pensar que a filtragem polifásica altera a resposta em frequência; ela produz a mesma saída que a filtragem direta seguida de subamostragem, apenas com menos operações por saída, porque a maioria dos produtos dos ramos é descartada.

## Conceitos relacionados

Esta aula se baseia em Aliasing espectral e filtros antialias e Filtros digitais FIR de fase linear. Ela prepara para Bancos de filtros wavelet de Haar e multirresolução e Filtragem de Wiener ótima para sinais ruidosos.
