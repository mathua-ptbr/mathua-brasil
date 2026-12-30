# Invariância da capacidade de canal sem memória sob realimentação

Com realimentação sem ruído, o codificador vê as saídas passadas do canal e pode adaptar as entradas futuras. Para um canal discreto sem memória, essa adaptatividade não pode aumentar a capacidade ordinária, embora a realimentação possa simplificar a codificação e melhorar o comportamento de erro em comprimento variável.

## Modelo de realimentação e invariância sem memória

Em um canal com realimentação, a entrada no instante $i$ pode depender da mensagem $W$ e de todas as saídas passadas $Y^{i-1}$, de modo que $X_i=f_i(W,Y^{i-1})$. O canal permanece sem memória na direção direta: $p(y_i\mid x_i,y^{i-1})=W(y_i\mid x_i)$. A realimentação não altera o alfabeto, a lei de ruído nem o número físico de usos do canal. A capacidade com realimentação é o supremo das taxas $\log_2 M/n$ para as quais se pode atingir erro de bloco tendendo a zero sob essas regras causais do codificador.

## A realimentação não pode aumentar a capacidade de um CDSM

O teorema da realimentação de Shannon afirma que, para um canal discreto sem memória, a capacidade ordinária e a capacidade com realimentação coincidem: $C_{\mathrm{fb}}=C$. Para a cota superior, expanda a informação da mensagem ao longo das saídas do canal:
$$\log_2 M=H(W)=I(W;Y^n)+H(W\mid Y^n)\le\sum_{i=1}^n I(W;Y_i\mid Y^{i-1})+1+P_e nR.$$
Como $X_i$ é uma função de $(W,Y^{i-1})$ e o canal é sem memória, condicionado a $Y^{i-1}$ o par $(W,X_i)$ tem o mesmo efeito sobre $Y_i$ através de $X_i$, logo $I(W;Y_i\mid Y^{i-1})\le I(X_i;Y_i\mid Y^{i-1})\le C$. Somando e dividindo por $n$, obtém-se a mesma cota de taxa da recíproca que no caso sem realimentação.

## Benefícios da realimentação em canais com apagamento

A realimentação pode simplificar esquemas de atingibilidade. Em um canal binário com apagamento e probabilidade de apagamento $\epsilon$, o transmissor pode retransmitir os símbolos apagados até que cheguem, dando um esquema ARQ com erro zero em comprimento variável. O número de transmissões de um símbolo é geométrico com probabilidade de sucesso $1-\epsilon$, então o número esperado de usos por símbolo entregue é $1/(1-\epsilon)$. A vazão medida em bits entregues por unidade de tempo de canal usado é $1-\epsilon=C_{\mathrm{BEC}}$, coincidindo com a capacidade invariante sob realimentação. A realimentação também pode ampliar capacidades de erro zero ou de comprimento variável sem alterar a capacidade ordinária.

## Teorema

Para todo canal discreto sem memória, a realimentação não aumenta a capacidade: $C_{\mathrm{fb}}=C$. Para uma cota superior, expanda a informação da mensagem ao longo das saídas:
$$H(W)=I(W;Y^n)+H(W\mid Y^n)\le\sum_{i=1}^n I(W;Y_i\mid Y^{i-1})+1+P_e nR.$$
Como $X_i$ é uma função de $(W,Y^{i-1})$ e o canal é sem memória, $I(W;Y_i\mid Y^{i-1})\le I(X_i;Y_i\mid Y^{i-1})\le C$, logo $R\le (nC+1)/(n(1-P_e))$. O argumento de atingibilidade sem realimentação se aplica sem alterações, de modo que as duas capacidades coincidem.

## Exemplo resolvido

Considere um BEC com probabilidade de apagamento $\epsilon=1/4$. Sua capacidade com ou sem realimentação é $C_{\mathrm{fb}}=1-1/4=0,75$ bits por uso. Com uma regra simples de retransmissão pelo canal de realimentação, o número esperado de usos por bit entregue é $1/(1-\epsilon)=1/(3/4)=4/3=1,333333$, cujo inverso é 0,75 bits por uso. Para um BSC com probabilidade de cruzamento $1/4$, a capacidade com realimentação ainda é $1-h_2(1/4)=0,188722$ bits por uso, exatamente o valor sem realimentação. A realimentação altera a conveniência de codificação, mas não esses números.

## Contraexemplo

A realimentação não aumenta a capacidade ordinária, mas pode alterar o desempenho com erro zero ou em comprimento finito. Em um BEC com qualquer $\epsilon>0$, códigos de comprimento fixo têm probabilidade positiva de pelo menos um apagamento e, portanto, não podem atingir erro zero em comprimento de bloco finito. Com realimentação sem ruído, um esquema de retransmissão atinge erro zero após um número aleatório finito de usos com probabilidade um e esperança finita. Assim, dizer que a realimentação é inútil é forte demais, enquanto dizer que ela aumenta a capacidade é falso.

### Erro comum

Um erro comum é permitir que o codificador escolha as entradas com base na realização atual do ruído, em vez de apenas nas saídas passadas, o que exigiria informação não causal do estado no transmissor e pode aumentar a capacidade. Outro erro é confundir a vazão esperada em comprimento variável com a capacidade em comprimento fixo; a capacidade é definida com comprimento de bloco fixo e erro médio tendendo a zero.

## Conceitos relacionados

Esta aula se baseia na recíproca da codificação de canal e nos modelos de BEC e se conecta a protocolos ARQ e à separação fonte-canal.
