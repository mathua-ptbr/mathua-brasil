# O Método de Gauss-Newton

## Mínimos Quadrados Não Lineares

Os mínimos quadrados não lineares minimizam uma soma de resíduos ao quadrado que dependem de forma não linear dos parâmetros. O método de Gauss-Newton lineariza os resíduos na estimativa atual.

A linearização transforma cada iteração em um problema de mínimos quadrados linear para o passo dos parâmetros. O passo é então somado à estimativa atual e o processo se repete.

O método funciona melhor quando os resíduos são pequenos na solução. Nesse caso, os termos de segunda ordem desprezados são irrelevantes e a convergência é rápida.

## As Equações Normais

O passo resolve as equações normais envolvendo o jacobiano dos resíduos. A matriz do sistema é a transposta do jacobiano multiplicada pelo jacobiano.

Essa matriz é quadrada, com uma linha e uma coluna por parâmetro. Ela é simétrica e semidefinida positiva, e é definida positiva quando o jacobiano tem posto coluna completo.

O lado direito é a transposta do jacobiano aplicada ao resíduo atual. Resolver o sistema fornece a variação dos parâmetros que melhor reduz o resíduo linearizado.

## Convergência

Para um modelo linear, o jacobiano é constante, de modo que o primeiro passo resolve o problema exatamente. Para um modelo não linear, normalmente são necessárias várias iterações.

Uma busca linear ou uma região de confiança costuma ser adicionada, pois um passo completo pode aumentar o resíduo. A versão amortecida é conhecida como Levenberg-Marquardt.

O método pode estagnar quando o jacobiano perde posto ou quando o modelo está mal escalonado. O escalonamento das colunas e um solucionador que revela o posto o tornam mais robusto na prática.
