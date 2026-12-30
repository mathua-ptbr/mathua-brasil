# Descida espelhada

O gradiente projetado mede distância com a norma euclidiana. A descida espelhada a mede com uma divergência escolhida para o conjunto viável, de modo que um simplex de probabilidade ou um cone positivo é tratado em sua própria geometria.

## A aplicação espelho

O método mapeia o iterado para um espaço dual, dá um passo de gradiente lá e mapeia de volta. A aplicação é escolhida de modo que a divergência entre iterados sucessivos seja barata e que o conjunto viável se torne simples no espaço dual.

## A cota de arrependimento

Para um simplex, a divergência de entropia fornece um arrependimento que cresce com o logaritmo da dimensão, e não com a dimensão em si. Essa diferença é a razão pela qual a descida espelhada aparece no aprendizado online e em problemas de especialistas.

## O trade-off

A divergência correta pode tornar um problema tratável, e uma errada faz de cada passo um subproblema implícito. A divergência é parte do modelo, não um detalhe de implementação.

Para verificar seu entendimento, mapeie para o espaço dual, use entropia em um simplex e combine a divergência com o conjunto.

A descida espelhada é a descida do gradiente na geometria que se ajusta ao conjunto de restrições, e a escolha da divergência é onde o método obtém sua vantagem.
