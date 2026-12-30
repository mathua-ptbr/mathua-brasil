# Pivoteamento parcial

**Pivoteamento parcial:** em cada etapa da eliminação, troque as linhas de modo que a maior entrada disponível na coluna atual se torne o pivô.

## Por que o tamanho do pivô importa

A eliminação divide pelo pivô e multiplica pelo multiplicador, de modo que um pivô muito pequeno produz um multiplicador grande e amplifica qualquer erro de arredondamento. Escolher a maior entrada disponível na coluna como pivô mantém os multiplicadores com valor absoluto no máximo igual a um, o que controla o crescimento do erro. A troca é registrada e aplicada também ao lado direito.

## Resolvido: evitando um pivô pequeno

Suponha que a entrada da diagonal seja muito pequena enquanto uma entrada abaixo dela seja grande. Sem a troca, o multiplicador é enorme e a eliminação amplifica gravemente o erro de arredondamento. Trocar as linhas coloca a entrada grande na diagonal, o multiplicador fica pequeno e a mesma solução é obtida com muito menos erro. A troca não altera em nada a resposta, apenas o modo como ela é calculada.

## A garantia e seus limites

O pivoteamento parcial mantém os multiplicadores limitados por um, o que na maioria dos casos práticos mantém o crescimento do erro modesto, embora seja possível construir matrizes que o derrotem. O pivoteamento completo, que busca em toda a submatriz restante, oferece uma garantia mais forte a um custo maior de controle. Uma coluna de pivô nula sinaliza uma matriz singular e exige um tratamento diferente, como mínimos quadrados.
