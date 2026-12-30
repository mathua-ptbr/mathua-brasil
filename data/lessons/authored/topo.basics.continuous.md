# Aplicações contínuas entre espaços

A continuidade é a ponte que permite que um espaço métrico dialogue com outro.

## Definição épsilon-delta

Uma função \(f: X \to Y\) entre espaços métricos é **contínua em um ponto** \(x_0 \in X\) quando pequenos deslocamentos em \(X\) produzem pequenos deslocamentos em \(Y\): para toda tolerância \(\varepsilon > 0\) existe um \(\delta > 0\) tal que, sempre que \(d_X(x, x_0) < \delta\), obtemos \(d_Y(f(x), f(x_0)) < \varepsilon\). A função é **contínua** quando isso vale em todos os pontos.

## Definição por conjuntos abertos

Essa é a mesma ideia \(\varepsilon\)-\(\delta\) da análise real: a saída pode ser fixada com qualquer precisão escolhendo-se a entrada com precisão suficiente. O que torna a topologia poderosa é uma reformulação puramente conjuntista: \(f\) é contínua exatamente quando a *imagem inversa* de todo conjunto aberto de \(Y\) é aberta em \(X\). Nenhuma distância é necessária para verificar isso, apenas quais regiões contam como abertas.

## Condições equivalentes

A partir dessa única caracterização, os teoremas clássicos decorrem sem esforço. Composições de aplicações contínuas são contínuas. Imagens contínuas de conjuntos conexos permanecem conexas, e as de conjuntos compactos permanecem compactas. E, em domínios compactos, funções contínuas a valores reais são limitadas e atingem seus extremos, o motor por trás de todo teorema de existência que você encontrará em otimização.
