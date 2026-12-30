# Quantização uniforme e limite da entropia diferencial

Quantizar uma variável contínua em uma grade discreta produz uma entropia discreta que cresce à medida que a grade se torna mais fina. A taxa de crescimento é exatamente $-\log_2\Delta$, o que liga a entropia diferencial às taxas de codificação discreta e à distorção do quantizador.

## Quantização uniforme e o limite da entropia diferencial

Um quantizador escalar uniforme com passo $\Delta>0$ particiona a reta real em intervalos $[k\Delta,(k+1)\Delta)$ e representa cada intervalo por um valor de reconstrução. A variável quantizada $X^{\Delta}$ tem massas de probabilidade $p_k=\int_{k\Delta}^{(k+1)\Delta}f(x)\,dx$. Para uma densidade $f$ que é integrável à Riemann em seu suporte, a identidade da soma de Riemann fornece
$$H(X^{\Delta})+\log_2\Delta\longrightarrow h(X)$$
quando $\Delta\to 0$, desde que a integral da entropia convirja. Equivalentemente, $H(X^{\Delta})\approx h(X)-\log_2\Delta$ para passo pequeno.

## Erro do quantizador e tamanho do passo

Se o valor de reconstrução é o ponto médio de cada célula e a densidade da fonte é suave em uma célula, o erro de quantização $e=X-X^{\Delta}$ é aproximadamente uniforme em $[-\Delta/2,\Delta/2]$. Sua média é zero e seu erro quadrático médio é
$$\mathbb E[e^2]\approx\frac1{\Delta}\int_{-\Delta/2}^{\Delta/2}t^2\,dt=\frac{\Delta^2}{12}.$$
Essa aproximação de alta resolução melhora à medida que o número de níveis aumenta. Para uma fonte com faixa limitada $R$ e $N$ células iguais, o passo é $\Delta=R/N$ e a distorção escala como $R^2/(12N^2)$.

## Taxa e resolução de quantizadores escalares

Um quantizador uniforme com $N$ níveis de reconstrução carrega no máximo $\log_2 N$ bits por amostra se o nível for codificado com um código de prefixo de comprimento fixo. Aumentar a resolução em um bit dobra $N$ e reduz $\Delta$ pela metade, reduzindo a distorção por um fator de quatro, ou cerca de 6,02 dB. A aproximação de alta resolução $H(X^{\Delta})\approx h(X)+\log_2(1/\Delta)$ diz que grades mais finas têm entropia discreta maior porque a mesma incerteza contínua é distribuída por mais células.

## Dedução

Um quantizador uniforme com passo $\Delta$ mapeia a densidade $f$ para as massas $p_k=\int_{k\Delta}^{(k+1)\Delta}f(x)\,dx$. Para $\Delta$ pequeno, $p_k\approx f(x_k)\Delta$, logo
$$H(X^{\Delta})=-\sum_k p_k\log_2 p_k\approx-\sum_k f(x_k)\Delta\log_2(f(x_k)\Delta)\longrightarrow h(X)+\log_2\frac1\Delta.$$
Com reconstrução pelo ponto médio, o erro é aproximadamente uniforme em $[-\Delta/2,\Delta/2]$, então $\mathbb E[e^2]\approx\Delta^2/12$; $N$ células em uma faixa $R$ dão $\Delta=R/N$ e distorção $R^2/(12N^2)$.

## Exemplo resolvido

Seja uma fonte contínua com entropia diferencial $h(X)=6$ bits, quantizada com passo $\Delta=2^{-3}=1/8$. A aproximação fornece
$$H(X^{\Delta})\approx h(X)+\log_2\frac1{\Delta}=6+\log_2 8=6+3=9\text{ bits}.$$
O erro de quantização para um quantizador uniforme com reconstrução pelo ponto médio e esse passo tem erro quadrático médio $\Delta^2/12=(1/64)/12=1/768\approx 0,001302$. Um quantizador com $N=256$ níveis tem taxa binária $\log_2 256=8$ bits por amostra. Se a faixa da fonte é $R=4$ e $N=256$, o passo é $4/256=1/64=0,015625$ e a distorção de alta resolução é $(1/64)^2/12\approx 0,0000203$.

## Contraexemplo

A aproximação $H(X^{\Delta})\approx h(X)-\log_2\Delta$ falha para grades grosseiras. Seja $X$ uniforme em $[0,1]$, de modo que $h(X)=0$ bits, e escolha $\Delta=2$. A grade tem no máximo uma célula ocupada, então $H(X^{\Delta})=0$ bits, enquanto a fórmula preveria $h-\log_2 2=-1$ bit, o que é impossível para uma entropia discreta. A identidade assintótica exige que $\Delta$ seja pequeno em relação à escala na qual a densidade varia e que a integral da entropia seja finita.

### Erro comum

Um erro comum é inverter o sinal e afirmar que uma quantização mais fina diminui a entropia discreta porque a entropia diferencial é fixa. Na verdade, um $\Delta$ menor aumenta $H(X^{\Delta})$ aproximadamente como $\log_2(1/\Delta)$, enquanto o erro de quantização diminui quadraticamente em $\Delta$. Outro erro é usar a fórmula do erro quadrático médio de alta resolução para quantizadores grosseiros com grande erro de sobrecarga ou granularidade.

## Conceitos relacionados

Esta aula se baseia na entropia diferencial e leva à teoria da taxa-distorção, ao projeto de quantizadores escalares e à aproximação discreta de fontes contínuas.
