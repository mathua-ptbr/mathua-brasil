# Folgas complementares

As folgas complementares emparelham cada restrição de desigualdade com o seu multiplicador e exigem que pelo menos um deles seja zero. Uma restrição com folga positiva tem preço zero, e um preço positivo significa que a restrição está ativa. A condição é necessária e suficiente para a otimalidade, juntamente com a viabilidade primal e dual.

## Testando um par

Para cada desigualdade, multiplique a folga pelo multiplicador e verifique que o produto é zero. Um produto positivo significa que o par não é complementar. O teste é aritmético uma vez conhecidas a folga e o multiplicador, e é a maneira mais rápida de confirmar uma solução proposta.

## Encontrando uma solução complementar

Dada uma base ótima, os multiplicadores vêm das equações duais e as folgas dos valores primais. O padrão complementar indica quais restrições podem estar ativas. Resolver o sistema menor resultante fornece o candidato, que é então verificado quanto à viabilidade e à otimalidade.

## Usando um multiplicador positivo

Um multiplicador positivo marca uma restrição ativa e mede o seu valor marginal. Um multiplicador zero em uma restrição ativa é permitido, mas um multiplicador positivo em uma restrição com folga não é. A distinção importa quando se cota um preço para relaxar uma restrição.

As folgas complementares são a ponte entre uma solução e os seus preços. Elas explicam quais restrições importam no ótimo e quais podem ser ignoradas localmente.
