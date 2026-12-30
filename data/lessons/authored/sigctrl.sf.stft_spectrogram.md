# Transformada de Fourier de tempo curto e resolução tempo-frequência

A transformada de Fourier de tempo curto analisa um sinal tanto no tempo quanto na frequência, calculando DFTs com janela em quadros sobrepostos. O comprimento do quadro determina simultaneamente o espaçamento entre bins de frequência e a resolução temporal, de modo que não se pode melhorar ambos sem limite. O espectrograma exibe o módulo da STFT ao quadrado ao longo do tempo e da frequência.

## Definição

Para um sinal discreto $x[n]$ e uma janela $w[n]$ de comprimento $L$, a STFT no índice de quadro $m$ e no índice de bin $k$ é $X(m,k)=\sum_{n=0}^{L-1}x[n+mH]w[n]e^{-j2\pi kn/L}$, onde $H$ é o tamanho do salto entre inícios de quadro. O espaçamento entre bins de frequência é $\Delta f=f_s/L$ e a duração do quadro é $L/f_s$. Para um sinal de $N$ amostras, o número de quadros completos é $\lfloor(N-L)/H\rfloor+1$ quando $N\ge L$. O espectrograma é $|X(m,k)|^2$. O princípio da incerteza tempo-frequência afirma que uma janela não pode ser localizada arbitrariamente bem no tempo e na frequência simultaneamente.

## Espaçamento entre bins do quadro

Dentro de cada quadro, os bins da DFT são espaçados por $f_s/L$ em hertz. Uma janela mais longa produz espaçamento de frequência mais fino e melhor separação de tons estacionários. O espaçamento entre bins depende do comprimento da janela $L$, não do tamanho do salto $H$; alterar o salto muda apenas a densidade com que os quadros são posicionados no tempo.

## Duração da janela e resolução temporal

Cada quadro cobre $L$ amostras, o que, à taxa de amostragem $f_s$, corresponde a um intervalo de tempo de $L/f_s$ segundos. Janelas mais curtas localizam eventos que mudam rapidamente com mais precisão, mas alargam cada pico espectral. Se a taxa de amostragem for expressa em kHz, o número de amostras dividido por kHz fornece milissegundos diretamente, pois um quilohertz significa uma amostra por milissegundo.

## Contagem de quadros e sobreposição de saltos

O primeiro quadro começa na amostra zero e cada quadro subsequente avança $H$ amostras. Quadros completos cabem até que a última janela termine dentro do sinal, resultando em $\lfloor(N-L)/H\rfloor+1$ quadros. Quando $H=L$, quadros adjacentes não se sobrepõem; quando $H<L$, eles se sobrepõem, e a fração de sobreposição é $(L-H)/L$. Quadros sobrepostos melhoram a continuidade visual e a redundância do espectrograma.

## Dedução

Multiplique o sinal por uma janela de análise deslocada que isola um segmento curto e calcule sua DFT. A multiplicação no domínio do tempo corresponde à convolução em frequência, de modo que o formato da janela define o borrão de resolução. A DFT das amostras do quadro de comprimento $L$ amostra a resposta em frequência contínua em múltiplos de $f_s/L$, e os inícios dos quadros são separados por $H$ amostras ou $H/f_s$ segundos. Dividir o registro em blocos sem sobreposição ou com sobreposição fornece a fórmula do piso para quadros completos.

## Exemplo resolvido

Para $f_s=1000$ Hz e $L=64$, o espaçamento entre bins de frequência é $1000/64=15{,}625$ Hz, que arredonda para 15,63 Hz. Para $L=128$ e $f_s=8$ kHz, a duração da janela é $128/8=16{,}00$ ms. Um registro de 1000 amostras analisado com $L=64$ e $H=16$ tem $\lfloor(1000-64)/16\rfloor+1=58+1=59$ quadros completos.

## Contraexemplo

Costuma-se afirmar que uma janela longa produz espectrogramas melhores em todos os aspectos. Considere uma gravação contendo dois cliques curtos separados por 10 ms, amostrada a 8 kHz. Uma janela de 256 amostras dura 32 ms, então ambos os cliques caem dentro do mesmo quadro e não podem mais ser resolvidos no tempo, ainda que a resolução em frequência seja excelente. Uma janela curta de 16 amostras separa os cliques no tempo, mas não consegue separar tons próximos em frequência.

### Erro comum

Um erro comum é calcular o espaçamento entre bins usando o tamanho do salto $H$ em vez do comprimento da janela $L$, ou supor que uma janela mais curta melhora a resolução em frequência. O compromisso da incerteza se move em direções opostas: um $L$ menor melhora a localização temporal e piora a resolução em frequência. Lembre-se também de que a fórmula da contagem de quadros conta apenas janelas completas e deve usar divisão inteira com piso.

## Conceitos relacionados

Esta aula se baseia em Janelamento finito e vazamento espectral e em Transformada discreta de Fourier e convolução circular. Ela prepara para Bancos de filtros wavelet de Haar e multirresolução e para a complexidade da transformada rápida de Fourier de Cooley-Tukey.
