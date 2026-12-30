# Atrasos de tempo e limitações de zeros no semiplano direito

Atrasos de tempo e zeros no semiplano direito são efeitos de fase não mínima: eles adicionam atraso de fase que não pode ser removido por modelagem comum de magnitude. Um atraso puro deixa a magnitude inalterada enquanto acumula fase proporcional à frequência. Zeros no semiplano direito, incluindo aproximações de Padé de atrasos, causam resposta inicial inversa e limitam a largura de banda alcançável.

## Definição

Um atraso de tempo puro de $T_d>0$ tem função de transferência $e^{-sT_d}$ e magnitude um em todas as frequências. Na frequência $f$ ou frequência angular $\omega=2\pi f$, sua fase é $-2\pi fT_d$ radianos ou $-360^\circ fT_d$ graus. Uma aproximação de Padé de primeira ordem é $e^{-sT_d}\approx\frac{1-sT_d/2}{1+sT_d/2}$, que introduz um zero no semiplano direito em $s=2/T_d$ e um polo no semiplano esquerdo em $s=-2/T_d$. Um fator de zero real no semiplano direito $(1-s/z)$ com $z>0$ tem magnitude $\sqrt{1+(\omega/z)^2}$ como um zero no semiplano esquerdo, mas contribui com fase $-\arctan(\omega/z)$ em vez de $+\arctan(\omega/z)$.

## Atraso de fase

A propriedade de deslocamento temporal da transformada de Fourier multiplica o espectro por $e^{-j\omega T_d}$, de modo que um atraso puro adiciona atraso de fase $-360^\circ f T_d$ quando $T_d$ está na mesma unidade de tempo que o inverso de $f$. Para $T_d=20$ ms e $f=25$ Hz, o atraso é $360\times25\times0,020=180^\circ$. Diferentemente de um polo racional, a fase do atraso continua diminuindo linearmente sem limite à medida que a frequência aumenta.

## Perda de margem de fase e margem de atraso

Se um laço sem atraso tem margem de fase $\mathrm{PM}_0$ graus na frequência de cruzamento de ganho $f$ em hertz, adicionar um atraso $T_d$ reduz a margem em $360^\circ f T_d$ graus. A margem de fase restante é $\mathrm{PM}_0-360^\circ fT_d$. O atraso no qual a margem restante chega a zero é a margem de atraso $\tau_{\max}=\mathrm{PM}_{0,\mathrm{rad}}/\omega_{gc}$. Uma margem restante negativa indica que o laço com atraso já cruzou a fronteira de estabilidade próximo àquele cruzamento.

## Atraso de fase de zero no semiplano direito

Calcule o fator $1-s/z$ em $s=j\omega$ para obter $1-j\omega/z$, cuja fase é $-\arctan(\omega/z)$. Em $\omega=z$ a fase é $-45^\circ$ e, à medida que a frequência cresce, aproxima-se de $-90^\circ$. No domínio do tempo, um zero no semiplano direito causa uma resposta inicial de saída na direção oposta à variação final em regime permanente quando um degrau é aplicado, fenômeno chamado de resposta inversa. Esse undershoot não pode ser removido por realimentação sem sacrificar velocidade ou exigir grande esforço de controle.

## Dedução

A propriedade de deslocamento temporal segue substituindo $t'=t-T_d$ na integral de Fourier: $\int x(t-T_d)e^{-j\omega t}\,dt=e^{-j\omega T_d}X(\omega)$. A exponencial tem módulo um e fase $-\omega T_d$, fornecendo a fórmula em graus após converter $\omega=2\pi f$ e multiplicar por $180/\pi$. Expandir $e^{-sT_d}$ e igualar à forma racional de primeira ordem produz o numerador de Padé $1-sT_d/2$, cujo zero em $2/T_d>0$ está no semiplano direito. Para o fator de zero, $|1-j\omega/z|=\sqrt{1+(\omega/z)^2}$ e seu argumento é o arco-tangente negativo.

## Exemplo resolvido

Um atraso $T_d=20$ ms na frequência 25 Hz dá fase $-360\times25\times0,020=-180,00^\circ$. Se um laço sem atraso tem margem de fase $50^\circ$ em 10 Hz e um atraso de 5 ms é adicionado, o atraso de fase é $360\times10\times0,005=18^\circ$, deixando $50-18=32,00^\circ$ de margem de fase. Um zero no semiplano direito com $z=4$ em $\omega=3$ rad/s tem fase $-\arctan(3/4)\approx-36,87^\circ$.

## Contraexemplo

Uma aproximação racional de primeira ordem $1/(1+sT_d)$ é às vezes usada para um atraso porque corresponde à queda de magnitude em baixa frequência. No entanto, sua fase tende a $-90^\circ$ à medida que a frequência cresce, enquanto a fase do atraso verdadeiro tende a menos infinito. Em frequência suficientemente alta ou ganho de laço suficientemente alto, o laço com atraso verdadeiro acumula $-180^\circ$ extras de fase que o modelo racional de primeira ordem nunca prevê, de modo que o modelo pode declarar um laço estável quando o laço real com atraso é instável.

### Erro comum

Os erros usuais são esquecer de converter milissegundos para segundos em $360 f T_d$ e pensar que um atraso de tempo altera a magnitude ou pode ser cancelado por um zero no semiplano esquerdo. Outro erro comum é tratar um zero no semiplano direito como se contribuísse com avanço de fase; sua magnitude corresponde à de um zero no semiplano esquerdo, mas sua fase é negativa, de modo que ele consome em vez de adicionar margem de fase. Por fim, a resposta inversa não pode ser eliminada simplesmente aumentando o ganho sem verificar as limitações de largura de banda.

## Conceitos relacionados

Esta aula se baseia em Margem de ganho, margem de fase e robustez e Sistemas de fase mínima e passa-tudo. Ela prepara para Arquitetura de controle PID e compromissos de sintonia e Filtragem de Kalman-Bucy, LQG e robustez H-infinito.
