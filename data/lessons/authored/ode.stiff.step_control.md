# Controle do tamanho do passo

Um solucionador para equações rígidas escolhe seu passo a partir de uma estimativa de erro e de uma restrição de estabilidade ao mesmo tempo. O controlador rejeita um passo cujo erro estimado excede a tolerância e aumenta o passo apenas enquanto a estimativa permanece pequena.

## A estimativa de erro

Um par embutido calcula duas aproximações de ordens diferentes a partir dos mesmos estágios. A diferença entre elas estima o erro local, e a estimativa é comparada com a tolerância após ser escalonada pelo tamanho da solução.

## O controlador

O novo passo é o passo antigo multiplicado por uma potência da razão entre a tolerância e o erro. Um fator de segurança impede que o controlador oscile, e limites inferior e superior evitam um colapso ou um salto enorme.

## Teto de estabilidade

Um método explícito também tem um passo máximo estável determinado pelo modo mais rápido. Um solucionador para equações rígidas remove esse teto por ser estável em todo o semiplano esquerdo, de modo que apenas a estimativa de precisão controla o passo.

Para verificar sua compreensão, compare o par embutido, aplique a lei de potência e identifique o modo rápido.

O controle do passo é o que torna um solucionador para equações rígidas eficiente, porque o passo acompanha a solução lenta em vez do transitório rápido.
