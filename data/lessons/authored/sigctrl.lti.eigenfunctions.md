# Exponenciais complexas como autofunções de sistemas LIT

As exponenciais complexas são autofunções de todo sistema LIT estável: a saída é a mesma exponencial multiplicada por um escalar complexo que depende da frequência. Essa propriedade converte equações diferenciais e de diferenças em equações algébricas e motiva tanto a análise de Fourier quanto a de Laplace. O autovalor é a função de transferência calculada na frequência complexa.

## Definição

Para um sistema LIT de tempo contínuo com resposta ao impulso $h$, a resposta a $x(t)=e^{st}$ é $y(t)=H(s)e^{st}$ sempre que a integral de Laplace $H(s)=\int_{-\infty}^{\infty}h(\tau)e^{-s\tau}\,d\tau$ converge absolutamente. Para um sistema LIT de tempo discreto, a resposta a $x[n]=z^n$ é $y[n]=H(z)z^n$ com $H(z)=\sum_{n=-\infty}^{\infty}h[n]z^{-n}$. Sobre a circunferência unitária $z=e^{j\Omega}$ e o eixo imaginário $s=j\omega$, essas funções são as transformadas de Fourier. A exponencial complexa é uma autofunção com autovalor $H(s)$ ou $H(e^{j\Omega})$.

## Resposta de autofunção em tempo contínuo

Para um sistema causal de primeira ordem $h(t)=Ae^{-at}u(t)$ com $a>0$, o autovalor em $s=j\omega$ é $H(j\omega)=A/(a+j\omega)$. Seu módulo é $A/\sqrt{a^2+\omega^2}$ e sua fase é $-\arctan(\omega/a)$. A entrada $x(t)=e^{j\omega t}$ produz $y(t)=H(j\omega)e^{j\omega t}$, de modo que uma entrada senoidal sofre o mesmo ganho e a mesma fase em todos os instantes.

## CC e resposta em frequência

Fazendo $s=0$, obtém-se o autovalor de CC $H(0)=\int h(\tau)\,d\tau$. Para $h(t)=Ae^{-at}u(t)$, isso vale $A/a$, então uma entrada constante de nível $C$ produz saída estacionária $CA/a$. Esse mesmo valor é o limite de $H(j\omega)$ quando a frequência tende a zero e é igual ao ganho BIBO apenas para respostas ao impulso não negativas. Entradas constantes sondam a área líquida sob a resposta ao impulso.

## Autofunções em tempo discreto

Para $h[n]=Ar^nu[n]$ com $|r|<1$, o autovalor em tempo discreto é $H(e^{j\Omega})=A/(1-re^{-j\Omega})$. Em $\Omega=\pi/2$, o denominador é $1+jr$, então o módulo é $A/\sqrt{1+r^2}$. Como $e^{j(\Omega+2\pi)n}=e^{j\Omega n}$, o autovalor discreto é periódico em $\Omega$ com período $2\pi$.

## Dedução

Substitua $x(t)=e^{st}$ na integral de convolução: $y(t)=\int h(\tau)e^{s(t-\tau)}\,d\tau=e^{st}\int h(\tau)e^{-s\tau}\,d\tau=H(s)e^{st}$. A integral é independente de $t$, então a exponencial atravessa o sistema inalterada, a menos do escalar $H(s)$. A demonstração discreta é a mesma, com um somatório. Para a resposta ao impulso de primeira ordem, calcular a integral dá $\int_0^{\infty}Ae^{-(a+s)\tau}\,d\tau=A/(a+s)$ quando $\operatorname{Re}(s)>-a$.

## Exemplo resolvido

Tome $h(t)=6e^{-2t}u(t)$ e a entrada $x(t)=e^{j4t}$. Então $|H(j4)|=6/\sqrt{2^2+4^2}=6/\sqrt{20}\approx1.3416$, que arredonda para 1,34. Para uma entrada constante de nível 5, $H(0)=6/2=3$, então o nível de saída é $5\times3=15$. Em tempo discreto, $h[n]=12(0,5)^nu[n]$ com $\Omega=\pi/2$ dá $|H(e^{j\pi/2})|=12/\sqrt{1+0,25}=12/\sqrt{1,25}\approx10,73$.

## Contraexemplo

A resposta ao impulso degrau unitário $h(t)=u(t)$ não é absolutamente integrável, e sua transformada de Laplace em $s=0$ não converge. Uma entrada constante $x(t)=1$ não produz um múltiplo constante de si mesma; a saída é a rampa $y(t)=tu(t)$. Assim, o enunciado de autofunção exige que a integral que define a transformada convirja, o que falha no polo $s=0$.

### Erro comum

Um erro comum é supor que qualquer entrada exponencial é autofunção, independentemente da estabilidade ou da região de convergência. Para um sistema exponencial instável ou uma frequência fora da região de convergência, a integral de convolução diverge e a relação de autofunção perde sentido. Outro erro é confundir o autovalor $H(j\omega)$ com seu módulo; o valor complexo carrega tanto o ganho quanto a fase.

## Conceitos relacionados

Esta aula se apoia em Integrais de convolução em tempo contínuo e Funções exponenciais de uma variável complexa. Ela prepara o terreno para Transformada de Fourier em tempo contínuo e dualidade, Transformada de Laplace bilateral e regiões de convergência e Transformada Z e regiões de convergência discretas.
