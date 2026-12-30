# Janelamento finito e vazamento espectral

Qualquer DFT de registro finito multiplica implicitamente o sinal por uma janela retangular, alargando cada tom em um lóbulo principal e um trem de lóbulos laterais. O vazamento faz com que a energia de uma frequência entre bins apareça em muitos bins. Janelas suavizadas, como a de Hann, trocam um lóbulo principal mais largo por lóbulos laterais muito menores, com espaçamento entre bins e largura de banda de ruído equivalente quantificáveis.

## Definição

Seja $x[n]$ amostrado à taxa $f_s$ e observado por $N$ amostras com janela $w[n]$, $0\le n\le N-1$. A DFT janelada é $X_w[k]=\sum_{n=0}^{N-1}x[n]w[n]e^{-j2\pi kn/N}$. O espaçamento entre bins adjacentes da DFT é $\Delta f=f_s/N$. A janela retangular $w[n]=1$ tem primeiro nulo positivo em $f_s/N$ e largura do lóbulo principal de nulo a nulo $2f_s/N$. A janela de Hann $w[n]=0.5-0.5\cos(2\pi n/(N-1))$ tem largura do lóbulo principal de nulo a nulo $4f_s/N$ e largura de banda de ruído equivalente $\mathrm{ENBW}=1.5f_s/N$.

## Espaçamento entre bins e primeiro nulo da janela retangular

A DFT amostra a frequência em múltiplos de $f_s/N$. Uma janela retangular de $N$ amostras tem uma transformada de núcleo de Dirichlet cujo primeiro zero positivo ocorre exatamente a um bin de distância, em $f_s/N$, e cuja largura de nulo a nulo é $2f_s/N$. Uma observação mais longa estreita o lóbulo principal e melhora a capacidade de separar dois tons com frequências próximas.

## Largura do lóbulo principal da janela de Hann

A janela de Hann é um cosseno elevado com suavização até zero em ambas as extremidades. No domínio da frequência, é uma soma de núcleos de Dirichlet deslocados que alarga o lóbulo principal para o dobro do da janela retangular. Sua largura de nulo a nulo é $4f_s/N$. O lóbulo principal mais largo é o preço pago por lóbulos laterais muito menores e vazamento reduzido de tons fortes fora do bin.

## Largura de banda de ruído equivalente

A largura de banda de ruído equivalente mede a largura de uma janela de ruído retangular ideal que passa a mesma potência total de ruído que a janela escolhida. Para a janela de Hann, ela equivale a 1,5 bins da DFT, portanto em hertz $\mathrm{ENBW}=1.5f_s/N$. A janela retangular tem ENBW igual a um bin. Ao estimar a densidade espectral de potência de ruído de banda larga, o ganho coerente da janela também deve ser levado em conta.

## Dedução

Multiplique o sinal de duração infinita por uma janela finita no tempo, o que convolve seu espectro com a transformada da janela e substitui cada tom puro por uma cópia deslocada dessa transformada. Para a janela retangular, some a série geométrica $\sum_{n=0}^{N-1}e^{-j2\pi fn T_s}$; seu módulo é $|\sin(\pi fNT_s)/\sin(\pi fT_s)|$, com zeros em múltiplos inteiros de $f_s/N$ afastados de zero. A janela de Hann é uma combinação linear de núcleos de janela retangular deslocados de um bin, dobrando a largura do lóbulo principal. Integrar a transformada da janela ao quadrado e dividir pelo seu pico ao quadrado fornece a ENBW em bins.

## Exemplo resolvido

Tome $f_s=1000$ Hz e $N=100$ amostras. O espaçamento entre bins é $1000/100=10$ Hz. O primeiro nulo da janela retangular fica a 10 Hz do centro do tom. Uma janela de Hann do mesmo comprimento tem largura de nulo a nulo $4\times1000/100=40$ Hz e ENBW $1.5\times1000/100=15$ Hz.

## Contraexemplo

Suponha $f_s=100$ Hz e $N=100$, de modo que os bins estejam espaçados de 1 Hz. Um tom puro de 5,5 Hz não cai sobre o centro de um bin. Sua DFT com janela retangular espalha energia por muitos bins em vez de aparecer em um único bin, e aumentar $N$ estreita o padrão de vazamento, mas nunca confina um tom fora do bin a um único bin. Um espectro de bin único ocorre apenas quando a frequência do tom é um múltiplo exato de bin e a observação contém um número inteiro de períodos.

### Erro comum

Os estudantes frequentemente confundem o espaçamento entre bins $f_s/N$ com a largura do lóbulo principal $2f_s/N$ ou $4f_s/N$, e afirmam erroneamente que uma janela mais longa elimina completamente o vazamento. Janelas mais longas reduzem o vazamento entre frequências próximas, mas tons fora do bin ainda vazam, a menos que a frequência do tom esteja exatamente no centro de um bin ou que se use um método de interpolação especializado. Outro erro é aplicar uma janela de Hann sem corrigir seu ganho coerente de cerca de um meio ao medir amplitudes.

## Conceitos relacionados

Esta aula se baseia na Transformada Discreta de Fourier e na convolução circular. Ela prepara para Filtros digitais FIR de fase linear, Transformada de Fourier de tempo curto e resolução tempo-frequência e Bancos de filtros wavelet de Haar e multirresolução.
