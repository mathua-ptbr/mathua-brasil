# Atrasos de retroalimentação e o repressilador genético

O repressilador é um circuito gênico sintético no qual três proteínas repressoras formam um ciclo: cada uma reprime o próximo promotor do anel. A retroalimentação negativa com um número ímpar de repressões pode produzir oscilações sustentadas quando a cooperatividade e o atraso são suficientemente grandes. O anel possui um estado estacionário simétrico cuja estabilidade depende do ganho de malha e do atraso de tempo ao longo do ciclo.

## Hipóteses do modelo

Em um repressilador de três genes, seja $m_i$ a concentração do repressor $i$ para $i=1,2,3$. O gene $i+1$ é reprimido pela proteína $i$ com produção de Hill $\frac{\alpha}{1+(m_i/K)^n}$ e degradação linear à taxa $\delta$. Um modelo simétrico reduzido agrupa a síntese de mRNA e a tradução em um único termo de produção e pode ser escrito como $\dot m_i=\frac{\alpha}{1+(m_{i-1}/K)^n}-\delta m_i$ com índices cíclicos. Como cada repressão é negativa, o produto de três interações negativas é uma retroalimentação negativa. Uma aproximação de retroalimentação com atraso substitui a resposta de Hill instantânea por um ganho de malha $g$ e um atraso $\tau$, resultando em $\dot Y=-\delta Y-gY(t-\tau)$. Assume-se que os parâmetros são idênticos para os três genes.

## O anel do repressilador e a repressão de Hill

No repressilador simétrico, cada gene tem a mesma função de produção $f(m)=\frac{\alpha}{1+(m/K)^n}$ avaliada no repressor a montante. No estado estacionário simétrico $m_1=m_2=m_3=m^*$, de modo que $\delta m^*=\frac{\alpha}{1+(m^*/K)^n}$. O fator de repressão transcricional em relação à produção máxima é $\frac{1}{1+(m/K)^n}$, que decresce de um em $m=0$ para um meio em $m=K$ e para zero quando $m\to\infty$. O módulo da inclinação da função de produção é $|f'(m)|=\frac{\alpha n (m/K)^{n-1}}{K[1+(m/K)^n]^2}$. No ponto de meia repressão $m=K$, isso se simplifica para $|f'(K)|=\frac{\alpha n}{4K}$. O anel tem comprimento ímpar três, de modo que pequenas perturbações podem se propagar ao longo da malha e retornar com sinal invertido após um atraso.

## Oscilações induzidas por atraso

Linearize um modelo simétrico de retroalimentação negativa com atraso $\dot Y=-\delta Y-gY(t-\tau)$ em torno de seu estado estacionário. Soluções exponenciais $Y=e^{\lambda t}$ satisfazem a equação característica $\lambda+\delta+g e^{-\lambda\tau}=0$. Para encontrar uma bifurcação de Hopf, faça $\lambda=i\omega$ com $\omega>0$. Separando as partes real e imaginária, obtém-se $\delta+g\cos(\omega\tau)=0$ e $\omega-g\sin(\omega\tau)=0$. Assim, $\cos(\omega\tau)=-\delta/g$ e $\omega=\sqrt{g^2-\delta^2}$, com a exigência $g>\delta$ para que $\omega$ seja real. O menor atraso positivo que satisfaz a condição de fase é $\tau_c=\frac{\arccos(-\delta/g)}{\sqrt{g^2-\delta^2}}$. Para $\tau<\tau_c$ o estado estacionário é estável; à medida que $\tau$ aumenta além de $\tau_c$, um par de autovalores cruza o eixo imaginário e surge um ciclo limite.

## Dedução

### Inclinação na meia repressão

Para um promotor com produção $P(m)=\frac{\alpha}{1+(m/K)^n}$, a derivada é $P'(m)=-\frac{\alpha n (m/K)^{n-1}}{K[1+(m/K)^n]^2}$. Em $m=K$, o fator $(m/K)^{n-1}=1$ e o denominador $[1+1]^2=4$, de modo que $|P'(K)|=\frac{\alpha n}{4K}$. Em unidades de concentração por tempo por concentração, essa inclinação determina o ganho de malha local quando a proteína atua sobre o próximo promotor. Em um repressilador, o produto das três inclinações negativas locais ao longo do anel determina a intensidade da retroalimentação linear; valores maiores de $\alpha$, expoente de Hill $n$ maior ou $K$ menor tornam a chave mais abrupta. Por exemplo, dobrar $\alpha$ dobra a inclinação local na meia repressão, enquanto dobrar $K$ a reduz à metade.

## Exemplo resolvido

Tome $\alpha=100$ por hora, $K=2$ unidades de concentração e $n=3$. Em $m=K=2$, a produção é $100/(1+1^3)=50$ por hora e o módulo da inclinação é $\alpha n/(4K)=100\cdot 3/(4\cdot 2)=37{,}5$ por hora por unidade de concentração. No modelo de retroalimentação com atraso com $g=2$ por hora e $\delta=1$ por hora, temos $g>\delta$ e $\omega=\sqrt{4-1}=\sqrt{3}\approx 1{,}732$ por hora. O ângulo de fase é $\arccos(-\delta/g)=\arccos(-0{,}5)=2\pi/3\approx 2{,}094$ radianos, de modo que $\tau_c=2{,}094/1{,}732\approx 1{,}209$ horas. Atrasos menores que cerca de 1,21 horas são previstos como estáveis nesses parâmetros linearizados.

## Contraexemplo e limitações

O modelo do repressilador ignora a separação de escalas de tempo entre mRNA e proteína ao agrupá-los em uma única equação. Em circuitos reais, o atraso transcricional costuma ser de minutos e a degradação proteica é lenta, de modo que a correspondência entre $\tau$ e as taxas moleculares não é única. A análise linear de Hopf prevê o início, mas não a amplitude nem a forma de onda da oscilação; a saturação não linear determina essas características. Se o coeficiente de Hill for muito baixo ou a produção muito fraca, o estado estacionário simétrico permanece estável e o repressilador não oscila mesmo com atraso. Por fim, o ruído pode causar flutuações de amplitude e difusão de fase em um repressilador de célula pequena, de modo que ciclos limite determinísticos superestimam a regularidade.

### Erro comum

Os estudantes frequentemente escrevem a equação característica com atraso como $\lambda+\delta+g e^{+\lambda\tau}=0$ com o sinal errado; para retroalimentação negativa o termo atrasado é $-gY(t-\tau)$, o que resulta em $+g e^{-\lambda\tau}=0$ após a substituição. Eles também esquecem a condição $g>\delta$; quando $g\le\delta$ a retroalimentação é fraca demais para superar a degradação e não existe frequência de Hopf. Por fim, podem chamar $\tau_c$ de período de oscilação; trata-se do atraso crítico para o início, enquanto o período de oscilação próximo ao início é $2\pi/\omega$.

## Conceitos relacionados

Esta aula se baseia no interruptor genético toggle e nas bifurcações de Hopf. Ela se conecta à biologia sintética, aos ritmos circadianos e ao controle por retroalimentação em células.
