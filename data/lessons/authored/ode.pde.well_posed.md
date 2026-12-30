# Problemas bem postos

Um problema de valor de contorno é bem posto quando tem exatamente uma solução e essa solução depende continuamente de seus dados. Hadamard separou os três requisitos porque um problema pode falhar em qualquer um deles e ainda assim parecer inofensivo.

## Os três requisitos

A existência pede que haja uma solução disponível, a unicidade pede que haja apenas uma, e a dependência contínua pede que uma pequena mudança nos dados produza uma pequena mudança na solução. Os três são necessários para que uma resposta numérica possa ser confiável.

## Falha pelos dados

O problema de Cauchy de Hadamard para a equação de Laplace é o contraexemplo padrão. Os dados de contorno podem ser alterados por uma quantidade arbitrariamente pequena enquanto a solução muda por uma quantidade arbitrariamente grande, de modo que o terceiro requisito falha mesmo que exista uma solução.

## Por que a definição importa

Uma discretização herda o condicionamento do problema contínuo. Um problema mal posto precisa de regularização antes da discretização, porque uma malha mais fina torna a resposta discreta pior em vez de melhor.

Para verificar sua compreensão, enuncie os três requisitos de Hadamard, enuncie os dados do problema de Cauchy e relacione o condicionamento à discretização.

A boa postura é uma propriedade do problema e de seus dados, não do método usado para resolvê-lo.
