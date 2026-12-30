# Teorema da amostragem de Nyquist-Shannon

O teorema da amostragem de Nyquist-Shannon estabelece quando um sinal de tempo contínuo de banda limitada pode ser reconstruído exatamente a partir de suas amostras. Ele define um limite inferior para a taxa de amostragem em termos da maior frequência do sinal. Na prática, os engenheiros também precisam de um filtro anti-aliasing e frequentemente escolhem um fator de sobreamostragem acima do limite teórico.

## Definição

Um sinal real $x(t)$ tem banda limitada a $f_{\max}$ quando sua transformada de Fourier se anula para $|f|>f_{\max}$. A amostragem ideal por impulsos à taxa $f_s=1/T_s$ produz a sequência $x[n]=x(nT_s)$. O teorema da amostragem afirma que, se $f_s>2f_{\max}$, então $x(t)$ é unicamente determinado por suas amostras e pode ser reconstruído pela interpolação sinc $x(t)=\sum_{n}x[n]\,\mathrm{sinc}((t-nT_s)/T_s)$. A taxa de Nyquist é $2f_{\max}$ e a frequência de Nyquist é $f_s/2$.

## Taxa mínima de amostragem

A taxa mínima que evita sobreposição espectral é o dobro da maior frequência: $f_{s,\min}=2f_{\max}$. Amostrar acima dessa taxa deixa uma banda de guarda entre as cópias espectrais replicadas. Por exemplo, um sinal com banda limitada a 12 kHz exige pelo menos 24 kHz de amostragem. Amostrar abaixo do limite faz as cópias se sobreporem e a energia de alta frequência se dobra para frequências mais baixas.

## Número de amostras em um intervalo

Na taxa mínima de $2f_{\max}$ amostras por segundo, uma duração $T$ contém $N=2f_{\max}T$ amostras. Para $f_{\max}=20$ kHz e $T=25$ ms, a contagem é $2\times20\times25=1000$ amostras, pois quilohertz vezes milissegundos é adimensional. Dobrar o tempo de observação dobra a contagem de amostras na mesma taxa.

## Razão de sobreamostragem e banda de guarda

A razão de sobreamostragem é $f_s/(2f_{\max})$, que é igual a um na taxa de Nyquist e maior que um na sobreamostragem. Se um filtro anti-aliasing exige uma banda de guarda de transição $g$ abaixo da frequência de Nyquist, a borda máxima utilizável da banda passante torna-se $f_s/2-g$. Escolher uma taxa de amostragem maior amplia a banda de transição disponível e relaxa a ordem do filtro analógico.

## Dedução

A amostragem multiplica $x(t)$ por um trem de impulsos de período $T_s$, cuja transformada de Fourier é outro trem de impulsos em múltiplos inteiros de $f_s$. A multiplicação no tempo torna-se convolução em frequência, então o espectro do sinal amostrado é $X_s(f)=\frac{1}{T_s}\sum_{k}X(f-kf_s)$. As cópias centradas em $kf_s$ têm cada uma largura $2f_{\max}$. Elas são disjuntas exatamente quando $f_s- f_{\max}>f_{\max}$, isto é, $f_s>2f_{\max}$, e então um filtro passa-baixa ideal em $f_s/2$ recupera $X(f)$.

## Exemplo resolvido

Um sinal com banda limitada a 12 kHz exige uma taxa mínima de amostragem de $2\times12=24$ kHz. Um sinal com $f_{\max}=20$ kHz amostrado em sua taxa de Nyquist por 25 ms produz $2\times20\times25=1000$ amostras. Se um sinal com frequência mais alta de 40 kHz é amostrado a 100 kHz, a razão de sobreamostragem é $100/(2\times40)=1.25$.

## Contraexemplo

No limite $f_s=2f_{\max}$, a reconstrução pode falhar mesmo que a fórmula dê igualdade. Tome $f_{\max}=500$ Hz e $f_s=1000$ Hz com $x(t)=\sin(2\pi\cdot500t)$. Toda amostra em $t=n/1000$ é $\sin(\pi n)=0$, então a sequência de amostras é identicamente nula e não pode distinguir a senoide não nula do sinal nulo. A desigualdade estrita ou um tratamento cuidadoso do limite é necessário para uma reconstrução robusta.

### Erro comum

Um erro comum é usar $f_s=f_{\max}$ em vez de $2f_{\max}$, ou confundir a taxa de Nyquist $2f_{\max}$ com a frequência de Nyquist $f_s/2$. Outro erro é acreditar que o processamento digital pós-amostragem pode remover o aliasing; uma vez que o conteúdo de alta frequência se dobra para a banda base, ele é indistinguível de um sinal genuíno de baixa frequência. O anti-aliasing deve ocorrer antes da amostragem.

## Conceitos relacionados

Esta aula se baseia em Transformada de Fourier de tempo contínuo e dualidade e Transformada de Fourier de tempo discreto e periodicidade espectral. Ela prepara para Aliasing espectral e filtros anti-aliasing e Decimação, interpolação e reamostragem polifásica.
