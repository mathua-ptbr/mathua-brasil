# Regra de Boole

A regra de Boole integra ao longo de quatro subintervalos usando cinco valores da função e um conjunto fixo de pesos.

## Os pesos de cinco pontos

A regra de Boole usa os pesos 7, 32, 12, 32 e 7. A soma ponderada é \(7f_0+32f_1+12f_2+32f_3+7f_4\).

Os pesos somam 90. A simetria em torno do valor central faz parte da regra.

O padrão não é o mesmo da regra de Simpson, que usa três pontos.

## A estimativa da integral

Com passo \(h\), a estimativa é \((2h/45)\) vezes a soma ponderada. O fator 2/45 vem da integração do polinômio interpolador de grau 4.

Quando \(h=45\), o fator é 2, o que facilita os cálculos manuais. A regra é exata para polinômios até o grau 5.

A regra não é exata para um polinômio geral de grau 6, portanto o erro é de ordem \(h^6\).

## Boole composta

Uma regra composta aplica a regra de Boole a painéis de quatro subintervalos. Painéis adjacentes compartilham extremidades.

Para \(m\) painéis, o número de valores distintos da função é \(4m+1\). Reutilizar as extremidades compartilhadas evita avaliações extras.

O erro composto é a soma dos erros dos painéis, e é por isso que painéis suaves são preferíveis.
