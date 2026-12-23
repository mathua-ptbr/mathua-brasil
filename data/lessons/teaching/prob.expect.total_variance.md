# A Lei da Variância Total

**Lei da variância total:** a variância total se decompõe na média das variâncias condicionais mais a variância das médias condicionais, $Var(X) = E[Var(X \mid Y)] + Var(E[X \mid Y])$.

## Variância dentro mais variância entre

O primeiro termo é a variação que resta dentro das fatias, calculada em média sobre elas, e o segundo é a variação dos centros das fatias. Se as fatias são internamente dispersas, o primeiro termo é grande; se seus centros diferem, o segundo é. Os dois se somam porque o termo cruzado se anula pela propriedade da torre.

## Resolvido: dois grupos igualmente prováveis

Uma variável $Y$ tem a mesma probabilidade de assumir qualquer um de seus dois valores. Dado $Y$, a média condicional de $X$ é zero ou dois, e a variância condicional é um ou três. A média das variâncias condicionais é dois, a variância das médias é $(0 - 2)^2/4 = 1$, e a variância total é três. Ler os dois componentes separadamente mostra de onde vem a dispersão.

## Por que os termos são apenas esses

Expandindo a variância como o segundo momento menos o quadrado da média, e substituindo as versões condicionais, restam exatamente os dois termos. O aparente termo cruzado tem média zero porque $E[X - E[X \mid Y] \mid Y]$ é zero dentro de cada fatia. Saber desse cancelamento é o motivo pelo qual a identidade vale sem qualquer hipótese adicional.
