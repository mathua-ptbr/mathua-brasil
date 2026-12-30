# Correção de viés em métodos adaptativos

As médias adaptativas começam em zero e, portanto, são enviesadas em direção a zero no início do treinamento. A correção de viés divide por um menos o decaimento elevado ao número de passos.

## O tamanho do viés

Após k passos, uma média com decaimento tem peso um menos o decaimento elevado a k sobre a amostra atual. O peso que falta é o viés, e ele é maior nos primeiros passos.

## A correção

Dividir por um menos o decaimento elevado a k restaura a escala de uma média sobre as amostras vistas. Tanto o primeiro quanto o segundo momento são corrigidos da mesma forma.

## O efeito sobre os passos

Sem correção, os primeiros passos são pequenos demais e o denominador é pequeno demais. Corrigir ambos os momentos faz com que os passos iniciais tenham boa escala, o que é mais importante quando o treinamento é curto.

Para verificar seu entendimento, calcule o peso que falta, divida por um menos o decaimento elevado a k e evite passos iniciais minúsculos.

A correção de viés é um fator pequeno com grande efeito sobre os primeiros cem passos, que é exatamente onde uma atualização mal escalada pode desperdiçar um treinamento.
