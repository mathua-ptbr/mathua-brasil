# Lei do resfriamento de Newton

**Lei do resfriamento de Newton:** A taxa com que um objeto esfria é proporcional à diferença entre sua temperatura e a temperatura ambiente: $T' = -k(T - T_{env})$ com $k > 0$. A solução é $T(t) = T_{env} + (T_0 - T_{env})e^{-kt}$.

## A taxa acompanha a diferença de temperatura

Quando o objeto está longe da temperatura ambiente, ele esfria rapidamente; à medida que a diferença diminui, o resfriamento desacelera. O modelo, portanto, prevê uma aproximação exponencial em vez de linear, e a constante $k$ depende do objeto e de seu entorno.

## Resolvido: um corpo em resfriamento

1. Um corpo a 90 °C é colocado em uma sala a 20 °C, e o modelo é $T(t) = 20 + 70e^{-0,1t}$.
2. O excesso de temperatura é $70e^{-0,1t}$.
3. Após 10 minutos, o excesso é $70e^{-1} \approx 25,75$, então o corpo está a aproximadamente 45,75 °C.

## O limite ambiente

Quando $t \to \infty$, o termo exponencial se anula e $T \to T_{env}$: o objeto se aproxima da temperatura ambiente, mas nunca a ultrapassa no modelo. A temperatura ambiente é o termo constante, e a temperatura inicial é $T_{env}$ mais o coeficiente da exponencial. Um $k$ negativo modelaria um aquecimento que se afasta do valor ambiente, o que é não físico para um resfriamento passivo.
