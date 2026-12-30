# Perda hinge

## Margem

A margem de um classificador é o rótulo multiplicado pelo escore. Uma margem positiva significa que a previsão está do lado correto. Uma margem de pelo menos um é necessária para perda hinge nula.

A margem combina o rótulo verdadeiro e o escore em um único número. Ela não é o mesmo que o escore isolado.

## Perda

A perda hinge é o máximo entre zero e um menos a margem. Uma margem acima de um não contribui com perda alguma. Uma margem abaixo de um contribui com uma penalidade positiva que cresce à medida que a margem se torna mais negativa.

A perda é linear por partes. Ela pune erros confiantes mais do que previsões corretas incertas.

## Subgradiente

O subgradiente da perda hinge em relação ao escore é o rótulo negativo quando a margem está abaixo de um, e zero caso contrário. Na margem igual a um, o subgradiente é multivalorado, e qualquer um dos extremos pode ser usado.

O subgradiente orienta a atualização. Um subgradiente nulo significa que o exemplo já está correto com margem suficiente e não move o classificador.

Uma verificação final é reafirmar a resposta nas unidades e no contexto da pergunta original. Se o resultado for plausível e as unidades coincidirem, o cálculo está pronto.
