# Filtros IIR: Butterworth, Chebyshev e transformada bilinear

Filtros de resposta ao impulso infinita usam realimentação para obter corte abrupto com ordem baixa em comparação com projetos FIR. Protótipos analógicos clássicos como Butterworth e Chebyshev fornecem formas de magnitude padrão, e a transformada bilinear os mapeia para filtros de tempo discreto estáveis. O pré-distorção de frequência (prewarping) deve compensar o mapeamento não linear do eixo de frequência.

## Definição

Um filtro IIR tem função de transferência racional com denominador não nulo, utilizando recursivamente saídas passadas. A magnitude ao quadrado do passa-baixa de Butterworth é $|H(j\omega)|^2=1/(1+(\omega/\omega_c)^{2N})$ para ordem $N$. A banda de passagem do Chebyshev tipo I é $|H(j\omega)|^2=1/(1+\varepsilon^2T_N^2(\omega/\omega_c))$, onde $T_N$ é o polinômio de Chebyshev e a ondulação $R$ em decibéis satisfaz $\varepsilon=\sqrt{10^{R/10}-1}$. A transformada bilinear substitui $s=\frac{2}{T}\frac{z-1}{z+1}$ com $T=1/f_s$, mapeando o círculo unitário para o eixo imaginário e o semiplano esquerdo para o disco unitário. Para posicionar uma frequência de corte digital $f_d$ em $f_d$ após o mapeamento bilinear, pré-distorça a frequência analógica para $f_a=\frac{f_s}{\pi}\tan(\frac{\pi f_d}{f_s})$.

## Atenuação e ordem de Butterworth

Em uma frequência $\omega=r\omega_c$ a magnitude de Butterworth é $1/\sqrt{1+r^{2N}}$, então a atenuação em decibéis é $10\log_{10}(1+r^{2N})$. Ordem mais alta aumenta a inclinação na frequência de corte e torna a banda de passagem mais plana ao custo de mais polos e uma transição de fase mais abrupta. Em $r=1$ toda ordem tem atenuação $10\log_{10}2\approx3{,}01$ dB.

## Parâmetro de ondulação da banda de passagem de Chebyshev

Filtros de Chebyshev permitem comportamento de ondulação uniforme na banda de passagem em troca de uma transição mais íngreme do que Butterworth de mesma ordem. O parâmetro de ondulação é determinado unicamente pela ondulação permitida $R$ em decibéis: $\varepsilon=\sqrt{10^{R/10}-1}$. Para $R=1$ dB isso dá $\varepsilon\approx0{,}5088$, e para $R=3$ dB dá $\varepsilon\approx0{,}9976\approx1{,}00$.

## Pré-distorção bilinear

A transformada bilinear comprime todo o eixo de frequência analógico no intervalo digital finito $(-f_s/2,f_s/2)$. Para atingir uma frequência de corte digital especificada $f_d$, uma frequência de corte do protótipo analógico deve ser posicionada no valor pré-distorcido $f_a=(f_s/\pi)\tan(\pi f_d/f_s)$. Para uma frequência de corte de um quarto da taxa de amostragem $f_d=f_s/4$, a tangente é igual a um e a frequência analógica pré-distorcida é $f_s/\pi\approx0{,}3183f_s$, substancialmente maior que o valor não distorcido $f_s/4$.

## Dedução

Os polos de Butterworth são obtidos escolhendo $|H(j\omega)|^2$ com derivadas maximamente planas na origem e posicionando $2N$ polos sobre um círculo de raio $\omega_c$ no semiplano esquerdo. Substituindo na magnitude ao quadrado obtém-se a fórmula de atenuação. Os polinômios de Chebyshev satisfazem $T_N(\cos\theta)=\cos(N\theta)$, então na banda de passagem $|H|$ oscila entre 1 e $1/\sqrt{1+\varepsilon^2}$; igualando a razão pico-vale à ondulação especificada obtém-se $\varepsilon^2=10^{R/10}-1$. A substituição bilinear mapeia $z=e^{j2\pi f_d/f_s}$ para $s=j\frac{2}{T}\tan(\pi f_d/f_s)$, e dividindo por $2\pi$ converte frequência angular em cíclica, produzindo $f_a=(f_s/\pi)\tan(\pi f_d/f_s)$.

## Exemplo resolvido

Um filtro de Butterworth de segunda ordem em $\omega=2\omega_c$ tem atenuação $10\log_{10}(1+2^{4})=10\log_{10}17\approx12{,}30$ dB. Um filtro de Chebyshev tipo I com ondulação $R=1$ dB tem $\varepsilon=\sqrt{10^{0{,}1}-1}=\sqrt{0{,}2589}\approx0{,}51$. Uma frequência de corte digital em um quarto de $f_s=1000$ Hz é pré-distorcida para $f_a=(1000/\pi)\tan(\pi/4)=1000/\pi\approx318{,}31$ Hz.

## Contraexemplo

Se um projetista toma a frequência de corte digital desejada de 250 Hz em $f_s=1000$ Hz e define a frequência de corte do protótipo analógico diretamente em 250 Hz sem pré-distorção, o mapeamento bilinear posiciona a frequência de corte digital final onde $\tan(\pi f_d/f_s)=\pi/4$, o que dá $f_d/f_s=\arctan(\pi/4)/\pi\approx0{,}2119$ e $f_d\approx211{,}9$ Hz em vez de 250 Hz. A omissão desloca a frequência de corte para baixo em cerca de trinta e oito hertz, mostrando por que a pré-distorção é necessária sempre que a precisão da frequência de corte importa.

### Erro comum

Erros frequentes incluem usar $10^{R/20}$ em vez de $10^{R/10}$ no parâmetro de ondulação, esquecer que $R$ em decibéis é uma razão de potência para magnitude ao quadrado e aplicar a transformada bilinear sem pré-distorção. Outro erro é supor que um filtro de ordem mais alta é sempre melhor: ordem alta aumenta a defasagem, a sensibilidade numérica e o risco de erros de quantização dos coeficientes.

## Conceitos relacionados

Esta aula se baseia em Polos, zeros e resposta em frequência geométrica, Transformada de Laplace bilateral e regiões de convergência e Transformada Z e regiões de convergência discretas. Ela prepara para Filtros digitais FIR de fase linear e Filtragem de Kalman-Bucy, LQG e robustez H-infinito.
