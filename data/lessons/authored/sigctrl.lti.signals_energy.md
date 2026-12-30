# Sinais contínuos e discretos, energia e potência

Os sinais são classificados pelo domínio do tempo e pelo fato de sua energia ou potência média ser finita. A energia mede a amplitude quadrática total acumulada ao longo de todo o tempo, enquanto a potência média mede a taxa de entrega de energia no longo prazo. Distinguir as duas evita aplicar fórmulas de energia finita a formas de onda periódicas persistentes.

## Definição

Um sinal de tempo contínuo é uma função $x:\mathbb{R}\to\mathbb{C}$ e um sinal de tempo discreto é uma sequência $x:\mathbb{Z}\to\mathbb{C}$. Um sinal contínuo tem energia total $E=\int_{-\infty}^{\infty}|x(t)|^2\,dt$ quando a integral imprópria converge. Sua potência média é $P=\lim_{T\to\infty}\frac{1}{2T}\int_{-T}^{T}|x(t)|^2\,dt$ quando o limite existe. Um sinal discreto tem energia $E=\sum_{n=-\infty}^{\infty}|x[n]|^2$ e potência média $P=\lim_{N\to\infty}\frac{1}{2N+1}\sum_{n=-N}^{N}|x[n]|^2$. Um sinal é um sinal de energia quando $0<E<\infty$ e um sinal de potência quando $0<P<\infty$ com $E=\infty$.

## Energia de exponenciais decrescentes e sequências geométricas

Para uma exponencial contínua causal $x(t)=Ae^{-at}u(t)$ com $a>0$, o sinal é zero para $t<0$ e a energia é $E=\int_0^{\infty}A^2e^{-2at}\,dt=A^2/(2a)$. Para uma sequência geométrica discreta causal $x[n]=Ar^nu[n]$ com $0<r<1$, a energia é $E=\sum_{n=0}^{\infty}A^2r^{2n}=A^2/(1-r^2)$. Ambas as fórmulas exigem decaimento; fazer $a=0$ ou $r=1$ faz a série divergir.

## Potência média de sinais periódicos

Para um sinal periódico $x(t)=D+A\cos(\omega t+\phi)$ com período $2\pi/\omega$, a componente DC tem valor quadrático médio $D^2$ e a senoide tem valor quadrático médio $A^2/2$. O termo cruzado tem média zero ao longo de um período, então a potência média é $P=D^2+A^2/2$. A fase $\phi$ não altera a potência média porque deslocar um cosseno preserva seu valor quadrático médio.

## Classificação em energia e potência

Um pulso isolado como $Ae^{-at}u(t)$ tem energia finita e potência média zero, porque a energia fixa está distribuída ao longo de um intervalo de tempo ilimitado. Uma forma de onda periódica como $D+A\cos(\omega t+\phi)$ tem energia infinita e potência média finita não nula. Alguns sinais não pertencem a nenhuma das classes: $x(t)=t^{-1/4}u(t-1)$ tem energia divergente e potência média tendendo a zero, o que mostra que energia infinita não implica potência média positiva.

## Dedução

Para a exponencial causal, substitua $|x(t)|^2=A^2e^{-2at}$ em $t\ge0$ e integre para obter $A^2[-e^{-2at}/(2a)]_0^{\infty}=A^2/(2a)$. A soma geométrica discreta é uma série de razão $r^2$ com primeiro termo $A^2$, então converge para $A^2/(1-r^2)$ precisamente quando $r^2<1$. Para o sinal periódico, escreva $x=D+A\cos\theta$ e expanda $|x|^2=D^2+2DA\cos\theta+A^2\cos^2\theta$. Ao longo de um período, o termo em cosseno tem média zero e $\cos^2\theta$ tem média $1/2$.

## Exemplo resolvido

Considere $x(t)=6e^{-4t}u(t)$. Sua energia é $36/(2\times4)=4.5$. Para $y[n]=3(0.5)^nu[n]$, a energia é $9/(1-0.25)=12$. Para $z(t)=2+5\cos(3t+\pi/4)$, a potência média é $2^2+5^2/2=4+12.5=16.5$.

## Contraexemplo

O degrau unitário $x(t)=u(t)$ às vezes é inserido na fórmula de energia exponencial com $a=0$. A integral $\int_0^{\infty}1\,dt$ diverge, então a conclusão de energia finita falha. Em vez disso, $u(t)$ tem energia infinita e potência média $1/2$ sob o limite simétrico; é um sinal de potência, e não um sinal de energia.

### Erro comum

Um erro comum é usar $A^2/(2a)$ para um sinal bilateral $Ae^{-a|t|}$. Esse sinal bilateral integra tanto em $t\ge0$ quanto em $t<0$, resultando em $E=A^2/a$, exatamente o dobro do valor causal. Sempre verifique se o sinal está multiplicado por $u(t)$ ou se estende nas duas direções do tempo.

## Conceitos relacionados

Esta aula se apoia em Integrais definidas e área e Módulo de um número complexo. Ela prepara Impulso unitário, degrau unitário e propriedade de peneiramento e Estabilidade BIBO e somabilidade absoluta.
