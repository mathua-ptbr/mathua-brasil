# Conjuntos de Treino, Validação e Teste

**Três divisões:** treino para ajustar parâmetros, validação para ajustar hiperparâmetros e escolher modelos, teste para reportar um único número final não enviesado. Tocar no teste durante o ajuste vaza informação e o número final mente.

## Exemplo resolvido: uma divisão em 5 folds

Considere um conjunto de dados de 1000 pontos com $k = 5$:
1. Corte em 5 folds de 200 pontos cada: o fold 1 contém os pontos 0–199, o fold 2 contém 200–399, e assim por diante.
2. A rodada 1 treina nos folds 2–5 (800 pontos) e valida no fold 1 (200 pontos).
3. Rotacione o fold deixado de fora 5 vezes e faça a média dos 5 erros de validação; essa média estima o erro de teste com variância menor do que qualquer divisão única.

Assim, a validação cruzada compra confiabilidade por meio da média: cada ponto é validado exatamente uma vez, e nenhuma divisão única sortuda decide o resultado.

## Exemplo resolvido: o custo de espiar

Considere uma divisão 70/15/15 de treino/validação/teste e uma busca sobre 50 configurações de hiperparâmetros:
1. Ajustar honestamente na validação escolhe a configuração com erro de validação 0,20; o teste então reporta cerca de 0,21, próximo, não enviesado.
2. Ajustar diretamente no teste escolhe a configuração com erro de teste 0,17, mas esse número foi otimizado, então dados novos veem cerca de 0,22.
3. A diferença de 0,05 é puro vazamento: a busca sobreajustou o próprio conjunto de teste.

Portanto, reporte no teste exatamente uma vez, depois que todas as escolhas estiverem congeladas; reutilizar transforma a estimativa não enviesada em mais uma métrica de treino.

## Quando uma única divisão basta

Com dados muito grandes, uma única divisão de validação já é estável: com um milhão de pontos, o ruído da divisão é desprezível e a validação em 5 folds custa 5 treinamentos completos em vão. Faça validação cruzada com dados pequenos; separe uma vez com dados grandes.
