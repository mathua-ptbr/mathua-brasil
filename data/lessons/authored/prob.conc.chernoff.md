# Limites de Chernoff

Os limites de Chernoff transformam uma função geradora de momentos em um limite exponencial para a cauda. O expoente é então otimizado para tornar o limite o menor possível.

## A função geradora de momentos

A função geradora de momentos de X é a esperança de e elevado a tX. Para uma variável de Bernoulli com probabilidade de sucesso p, ela é um menos p mais p e elevado a t. Suas derivadas em zero fornecem os momentos.

## Otimizando o expoente

O limite de Chernoff é e elevado a menos t a vezes a função geradora de momentos em t. Derivar o logaritmo em relação a t fornece o expoente ótimo. Para um evento unilateral, o valor na fronteira costuma dar a melhor escolha simples.

## O limite da cauda

Substituir o expoente escolhido no limite fornece um limite superior numérico para a probabilidade da cauda. O limite é exato como desigualdade, embora geralmente não seja justo. Ele é mais útil quando a função geradora de momentos tem uma forma fechada simples.

As três seções formam uma cadeia. A primeira nomeia o objeto, a segunda realiza o cálculo e a terceira lê o resultado em contexto. A prática pede uma família de cada seção para que os três movimentos permaneçam conectados.
