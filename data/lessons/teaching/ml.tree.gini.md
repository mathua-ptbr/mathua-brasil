# Impureza de Gini

**Impureza de Gini:** Para um nó com probabilidades de classe $p_i$, a impureza de Gini é $1 - \sum p_i^2$. É a probabilidade de que dois exemplos sorteados aleatoriamente do nó tenham classes diferentes, então 0 significa puro e valores maiores significam mais misturado.

## Medindo o quão misturado um nó está

Para duas classes com proporções $p$ e $1-p$, a impureza é $2p(1-p)$, que é máxima em $p = 0,5$. Uma divisão é escolhida para reduzir a impureza ponderada dos filhos, e a redução é a informação que a divisão proporciona.

## Resolvido: Gini para 3 e 1

1. Um nó contém 3 exemplos de uma classe e 1 de outra.
2. As proporções são $3/4$ e $1/4$.
3. A impureza é $1 - (9/16 + 1/16) = 6/16 = 0,375$.

Um nó puro de 4 exemplos de uma classe tem impureza $1 - 1 = 0$, o melhor valor possível.

## Escolhendo a divisão que reduz a impureza

Para cada divisão candidata, calcule a impureza dos filhos esquerdo e direito, pondere cada um pela sua parcela dos exemplos e subtraia da impureza do nó pai. A divisão com a maior redução vence. Gini e entropia geralmente escolhem divisões semelhantes; Gini evita logaritmos e é o padrão em muitas implementações de árvores.
