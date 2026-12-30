# Compromisso entre largura de banda e potência e limite de Shannon

Os sistemas de comunicação trocam largura de banda por eficiência energética. O teorema de Shannon-Hartley fornece uma energia mínima por bit quando a largura de banda é ilimitada e mostra como a eficiência espectral e a energia necessária por bit se movem em direções opostas.

## Expansão de largura de banda e Eb/N0

Seja $R$ a taxa de bits em bits por segundo, $W$ a largura de banda em hertz, $E_b$ a energia por bit e $N_0/2$ a densidade espectral de potência do ruído. A potência do ruído é $N=N_0W$ e a potência do sinal é $S=E_bR$. Defina a eficiência espectral $r=R/W$ e o fator de expansão de largura de banda $b=W/R=1/r$. O teorema de Shannon-Hartley $R\le W\log_2(1+S/N)$ torna-se
$$r\le\log_2\left(1+\frac{E_b}{N_0}r\right).$$
Na igualdade, a energia necessária por bit satisfaz
$$\frac{E_b}{N_0}=\frac{2^r-1}{r}=b\left(2^{1/b}-1\right).$$

## O limite de Shannon com largura de banda infinita

Para taxa de bits e energia por bit fixas, aumentar a largura de banda $b\to\infty$ faz $2^{1/b}-1=\frac{\ln2}{b}+O(1/b^2)$ e, portanto,
$$\lim_{b\to\infty} b\left(2^{1/b}-1\right)=\ln 2\approx 0,693147.$$
Em decibéis, isso é $10\log_{10}(\ln 2)\approx -1,591\text{ dB}$. Este é o limite de Shannon: nenhum esquema de comunicação confiável pode operar abaixo de $E_b/N_0=\ln 2$ em unidades lineares, por mais largura de banda que esteja disponível. O limite é aproximado por cima à medida que a largura de banda cresce, de modo que, com largura de banda finita, a energia necessária por bit é estritamente maior que $\ln 2$.

## Eficiência energética versus eficiência espectral

Para eficiência espectral pequena $r\to 0$, o $E_b/N_0$ necessário se aproxima de $\ln 2$, o que é energeticamente eficiente, mas usa uma largura de banda enorme. Em $r=1$ bit por segundo por hertz, o $E_b/N_0$ necessário é $(2^1-1)/1=1$, que é 0 dB. Para obter $r=2$ bits por segundo por hertz, é preciso $(2^2-1)/2=1,5$, cerca de 1,761 dB. Aumentar a eficiência espectral acima de um custa, portanto, energia por bit exponencial. O compromisso é um limite universal para qualquer esquema de codificação confiável em um canal AWGN.

## Dedução

Defina $r=R/W$, $N=N_0W$ e $S=E_bR$. Shannon-Hartley fornece $R\le W\log_2(1+S/N)$, que, dividido por $W$, resulta em $r\le\log_2(1+(E_b/N_0)r)$. Resolver a igualdade para $E_b/N_0$ fornece $(2^r-1)/r$, e substituir $b=1/r$ fornece $b(2^{1/b}-1)$. Quando $b\to\infty$, $2^{1/b}-1=(\ln2)/b+O(b^{-2})$, então o produto tende a $\ln2$ por cima e, portanto, $E_b/N_0\ge\ln2$.

## Exemplo resolvido

Tome o fator de expansão de largura de banda $b=4$, de modo que cada bit é espalhado por quatro hertz de largura de banda. A energia necessária por bit é
$$\frac{E_b}{N_0}=4\left(2^{1/4}-1\right)=4(1,189207-1)=0,756828,$$
que é $-1,210$ dB. A diferença acima do limite de Shannon é $0,756828-\ln 2=0,756828-0,693147=0,063681$ em unidades lineares. Na eficiência espectral $r=2$ bits por segundo por hertz, a razão linear necessária é $(2^2-1)/2=1,5$, que equivale a $10\log_{10}1,5=1,760913$ dB. Esses valores mostram a rápida penalidade energética ao empurrar a eficiência espectral acima de um bit por segundo por hertz.

## Contraexemplo

O limite de Shannon não é 0 dB nem 1 em unidades lineares. O ponto de 0 dB corresponde à eficiência espectral $r=1$ bit por segundo por hertz, em que $(2^1-1)/1=1$. Usar o limite de largura de banda infinita com eficiência espectral finita subestima a energia necessária; por exemplo, em $r=2$ o mínimo real é 1,5 em unidades lineares ou 1,761 dB, e não $-1,591$ dB. Por outro lado, não se pode alcançar decibéis negativos abaixo de $-1,591$ dB adicionando mais largura de banda.

### Erro comum

Um erro comum é usar $2^r$ no lugar de $2^r-1$ ao inverter a equação da capacidade. Outro erro é afirmar que a largura de banda infinita faz $E_b/N_0$ tender a zero; ele tende a $\ln 2$ porque a potência do ruído cresce proporcionalmente à largura de banda. Por fim, a eficiência espectral $r$ é medida em bits por segundo por hertz e não deve ser confundida com a taxa total em bits por segundo.

## Conceitos relacionados

Esta aula se baseia em Shannon-Hartley e na capacidade do canal AWGN e se conecta a limites de codificação e à análise de orçamento de enlace.
