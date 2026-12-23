# Resolução

## Cláusulas e Resolventes

A resolução trabalha com cláusulas, que são disjunções de literais. Um literal é uma variável ou sua negação. Uma fórmula na forma normal conjuntiva é um conjunto de cláusulas que devem ser todas verdadeiras.

Duas cláusulas podem ser resolvidas quando uma contém uma variável e a outra contém sua negação. Elimine o par complementar e una os literais restantes para formar o resolvente.

O resolvente é uma consequência lógica das duas cláusulas originais, portanto adicioná-lo preserva a satisfatibilidade.

## Deduzindo a Cláusula Vazia

A resolução repetida é um método de refutação completo para a lógica proposicional. Se um conjunto de cláusulas é insatisfatível, alguma sequência de resoluções deduz a cláusula vazia.

A cláusula vazia representa uma contradição. Deduzi-la prova que a fórmula original não tem atribuição satisfatível.

A resolução unitária é o caso especial em que uma das cláusulas originais é um único literal, e costuma ser a maneira mais rápida de expor uma contradição.

## Lendo uma Refutação

Conte os literais de um resolvente somando os tamanhos das cláusulas originais e subtraindo dois pelo par complementar. Um resolvente unitário tem um literal, e o resolvente vazio não tem nenhum.

Quando vários pares são complementares, resolva um par de cada vez e acompanhe as cláusulas produzidas. A ordem afeta o comprimento da dedução, mas não se existe uma refutação.

A resolução é a base dos solucionadores de satisfatibilidade práticos, que acrescentam heurísticas para escolher o próximo par.
