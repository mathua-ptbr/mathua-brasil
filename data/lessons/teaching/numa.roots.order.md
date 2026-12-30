# Ordem de Convergência

**Ordem de convergência:** o expoente p na relação entre erros sucessivos, $e_{k+1}$ em função de $e_k$ elevado à potência p, que mede quão rápido uma iteração melhora.

## Definindo a ordem

Quando o erro de um método satisfaz uma relação na qual cada novo erro é proporcional a uma potência do anterior, essa potência é a ordem. Ordem um é convergência linear, cada passo reduz o erro por um fator constante. Ordem dois é quadrática, cada passo aproximadamente dobra o número de dígitos corretos, e ordens mais altas melhoram ainda mais rápido.

## Resolvido: lendo a ordem a partir dos erros

Se três erros sucessivos são um décimo, um centésimo e um décimo de milésimo, a razão logarítmica dos dois últimos dividida pela dos dois primeiros dá dois. O erro está sendo elevado ao quadrado a cada passo, então o método é quadrático. Uma sequência de erros que apenas diminui por um fator constante daria ordem um.

## Estimando a ordem na prática

A ordem é estimada a partir dos erros observados pela mesma razão logarítmica, porque a constante exata na relação de erro é desconhecida. Métodos superlineares têm ordens estritamente entre um e dois, e a ordem do método da secante é a razão áurea. A estimativa é um diagnóstico que indica se um método está se comportando como sua teoria prevê.
