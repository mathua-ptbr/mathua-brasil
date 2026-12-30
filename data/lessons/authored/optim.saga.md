# O estimador SAGA

O SVRG precisa de uma passagem completa para se atualizar. O SAGA armazena um gradiente por amostra e atualiza uma única entrada por vez, de modo que nunca precisa de um gradiente completo após o início.

## A tabela de gradientes

O método mantém uma tabela com um gradiente armazenado por amostra. Um passo sorteia uma amostra, lê seu gradiente armazenado e substitui essa entrada pelo gradiente recém-calculado. O estimador combina o novo gradiente, a entrada antiga e a média da tabela.

## A atualização

A direção corrigida é o gradiente da nova amostra menos a entrada antiga armazenada mais a média corrente da tabela. A média é atualizada de forma incremental, de modo que o custo de um passo não cresce com o número de amostras.

## Memória e viés

A tabela custa um vetor de gradiente por amostra, que é o preço de evitar passagens completas. O estimador é não viesado em cada passo, e as entradas armazenadas convergem para os gradientes locais à medida que o iterado se estabiliza.

Para verificar seu entendimento, armazene um gradiente por amostra, subtraia a entrada antiga e gaste um vetor por amostra.

O SAGA troca memória proporcional ao número de amostras por um custo de passo que permanece constante, o que é adequado a problemas em que um gradiente completo é a operação cara.
