# Erro reverso e erro direto

Uma aproximação pode estar errada em duas direções. O erro direto pergunta o quão distante a resposta calculada está da resposta verdadeira. O erro reverso pergunta o quanto a entrada teria de mudar para que a resposta calculada fosse exata. Um método com erro reverso pequeno resolveu com precisão um problema próximo.

## Duas maneiras de errar

O erro direto é o mais familiar: \(|\hat x-x|\). Ele mede a distância entre a resposta que você obteve e a resposta que você queria. Um erro direto pequeno significa que os dígitos estão próximos.

O erro reverso mede o tamanho da perturbação nos dados. Se uma raiz calculada \(\hat x\) produz um resíduo pequeno \(f(\hat x)\), então \(\hat x\) é raiz exata de uma função ligeiramente diferente. O resíduo é a medida natural de erro reverso para o cálculo de raízes.

## Resíduos e erro reverso

O resíduo é \(f(\hat x)\), não \(f(x)\). Ele pode ser calculado sem conhecer a raiz verdadeira, e é isso que o torna prático. Um resíduo minúsculo significa que o ponto calculado está quase sobre o gráfico, mesmo que a raiz verdadeira esteja em outro lugar.

Resíduo e erro direto não são a mesma coisa. Um gráfico muito plano pode ter um resíduo pequeno longe da raiz, porque uma pequena variação de altura corresponde a uma grande variação horizontal. Um gráfico íngreme faz o oposto.

## Convertendo erro reverso em erro direto

Perto de uma raiz simples, a derivada converte um erro no outro: \(|\hat x-x|\approx |f(\hat x)|/|f'(x)|\). Um resíduo pequeno dividido por uma derivada pequena ainda pode resultar em um erro direto grande. Essa razão é o número de condição do problema da raiz.

A lição é reportar as duas grandezas. Um método que leva o resíduo a zero cumpriu sua tarefa no sentido reverso, mas a resposta ainda pode estar longe da raiz se o problema for mal condicionado. O condicionamento pertence ao problema; a estabilidade pertence ao algoritmo.
