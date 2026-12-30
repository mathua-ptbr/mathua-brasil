# Complexidade da transformada rápida de Fourier de Cooley-Tukey

A transformada rápida de Fourier de Cooley-Tukey calcula uma transformada discreta de Fourier recursivamente, separando os índices pares e ímpares. Para comprimentos que são potências de dois, ela reduz a contagem de operações de quadrática para $N\log_2 N$, reutilizando resultados intermediários entre estágios. Contar borboletas, multiplicações complexas e adições complexas verifica tanto as afirmações de complexidade quanto os orçamentos de implementação.

## Definição

Uma FFT radix-2 de decimação no tempo de comprimento $N=2^m$ organiza o cálculo em $m=\log_2 N$ estágios. Cada estágio realiza $N/2$ borboletas, e o número total de borboletas radix-2 é $(N/2)\log_2 N$. Cada borboleta combina dois valores com um fator de rotação complexo e requer uma multiplicação complexa e duas adições complexas no modelo de custo padrão. A DFT direta requer $N^2$ multiplicações complexas, enquanto a FFT requer $(N/2)\log_2 N$ multiplicações complexas e $N\log_2 N$ adições complexas.

## Decomposição radix-2 e contagem de borboletas

As amostras de índice par e as amostras de índice ímpar são transformadas cada uma como DFTs de metade do comprimento e depois combinadas com fatores de rotação. Uma transformada de comprimento $N$ tem, portanto, $\log_2 N$ estágios com $N/2$ borboletas por estágio. Por exemplo, uma transformada de comprimento oito tem três estágios e $3\times4=12$ borboletas. Processar $B$ quadros independentes multiplica toda contagem de operações por $B$.

## Economia de multiplicações complexas em relação à DFT direta

A avaliação direta de $N$ saídas a partir de $N$ amostras custa $N^2$ multiplicações complexas antes de explorar a simetria. A FFT radix-2 custa $(N/2)\log_2 N$ multiplicações complexas por transformada, então a quantidade de multiplicações economizadas é $N^2-(N/2)\log_2 N$ por transformada. Em $N=8$, isso é $64-12=52$ multiplicações complexas economizadas, e para $B$ quadros a economia total é $B$ vezes esse valor.

## Contagem de adições e orçamento de operações

Cada borboleta combina dois valores complexos com uma adição e uma subtração, então o número de adições complexas por transformada é o dobro da contagem de borboletas, ou seja, $N\log_2 N$. Em uma implementação em tempo real, o orçamento de operações por quadro deve multiplicar tanto as contagens de multiplicação quanto as de adição pela taxa de quadros. Isso torna o escalonamento $O(N\log N)$ decisivo para transformadas longas.

## Dedução

Escreva a DFT como $X[k]=E[k]+e^{-j2\pi k/N}O[k]$, em que $E$ e $O$ são as DFTs de comprimento $N/2$ das amostras pares e ímpares e o fator de rotação tem período $N/2$ em $k$. Calcular $E$ e $O$ recursivamente dá a recorrência $T(N)=2T(N/2)+O(N)$ com caso base $T(1)=0$, cuja solução é $O(N\log N)$. Contar uma borboleta por par de valores combinados em cada um dos $m$ estágios dá $mN/2$ borboletas. Duas adições e uma multiplicação por borboleta produzem as contagens de operações indicadas.

## Exemplo resolvido

Para $N=8$, temos $m=\log_2 8=3$. A contagem de borboletas é $3\times(8/2)=12$ por transformada. A DFT direta usa $8^2=64$ multiplicações complexas e a FFT usa 12, então 52 multiplicações são economizadas por transformada. A contagem de adições complexas é $N\log_2 N=8\times3=24$. Para dois quadros, os totais dobram para 24 borboletas, 104 multiplicações economizadas e 48 adições.

## Contraexemplo

A contagem de borboletas radix-2 não se aplica sem alterações a $N=6$. Como seis não é uma potência de dois, a transformada não pode ser dividida repetidamente em metades pares e ímpares iguais até o comprimento um; é necessário um algoritmo de raiz mista ou preenchimento com zeros até o comprimento oito. Citar $N/2\log_2 N$ decomposições para um inteiro arbitrário $N$ é, portanto, inválido.

### Erro comum

Um erro frequente é citar a contagem de multiplicações complexas da FFT como $N\log_2 N$ em vez de $(N/2)\log_2 N$, confundir adições com multiplicações, ou esquecer que a transformada deve ser preenchida com zeros ou fatorada quando o comprimento não é uma potência de dois. Outro é multiplicar as contagens de operações por transformada pelo número de estágios duas vezes; a contagem de estágios e as borboletas por estágio já dão o total.

## Conceitos relacionados

Esta aula se baseia na transformada discreta de Fourier e na convolução circular. Ela prepara para a transformada de Fourier de curta duração e resolução tempo-frequência e para os bancos de filtros wavelet de Haar e multirresolução.
