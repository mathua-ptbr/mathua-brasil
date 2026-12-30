# Codificação distribuída de fontes e teorema de Slepian-Wolf

A codificação de Slepian-Wolf comprime fontes correlacionadas que são codificadas separadamente e decodificadas conjuntamente. Seu resultado central é que codificadores separados podem atingir a mesma taxa total como se tivessem acesso conjunto a ambas as fontes.

## Configuração da codificação distribuída de fontes

Sejam $(X_i,Y_i)$ pares i.i.d. extraídos de uma distribuição conjunta $p(x,y)$ sobre alfabetos finitos. O codificador 1 observa apenas a sequência $X^n$ e envia um índice a uma taxa de $R_1$ bits por símbolo da fonte para um decodificador. O codificador 2 observa apenas $Y^n$ e envia um índice a uma taxa de $R_2$. O decodificador vê ambos os índices e deve reconstruir $(X^n,Y^n)$ com probabilidade de erro tendendo a zero. Nenhum codificador conhece a sequência da outra fonte, de modo que as palavras-código para $X^n$ não podem depender de $Y^n$, embora o codificador possa conhecer as estatísticas conjuntas $p(x,y)$.

## Região de taxas de Slepian-Wolf

O teorema de Slepian-Wolf afirma que a região de taxas atingível para erro de bloco tendendo a zero é o conjunto de pares $(R_1,R_2)$ que satisfazem
$$R_1\ge H(X\mid Y),\qquad R_2\ge H(Y\mid X),\qquad R_1+R_2\ge H(X,Y).$$
Como $H(X,Y)=H(X)+H(Y\mid X)=H(Y)+H(X\mid Y)$, a região é um pentágono ilimitado com dois pontos extremos $(H(X\mid Y),H(Y))$ e $(H(X),H(Y\mid X))$. A restrição de taxa soma é a entropia conjunta, de modo que a codificação separada distribuída não paga uma penalidade extra de taxa soma em relação à codificação conjunta. Os extremos atingem os limites individuais de entropia condicional.

## Atingibilidade por binning aleatório e pontos extremos

A atingibilidade usa binning aleatório. Atribua cada $x^n$ típico uniformemente ao acaso a um de $2^{nR_1}$ bins e cada $y^n$ típico a um de $2^{nR_2}$ bins. O decodificador procura um par nos bins recebidos que seja conjuntamente típico no tipo escolhido. A contagem de empacotamento pelo método dos tipos mostra que a probabilidade de um par falsamente conjuntamente típico tende a zero quando as três desigualdades são satisfeitas. No extremo $(H(X\mid Y),H(Y))$, o codificador 2 envia sua descrição comprimida completa e o codificador 1 envia um índice de bin a uma taxa condicional $H(X\mid Y)$ que resolve $X^n$ uma vez que $Y^n$ é conhecido no decodificador.

## Teorema

Para pares i.i.d. $(X_i,Y_i)$ codificados separadamente e decodificados conjuntamente, a região de taxas atingível para erro de bloco tendendo a zero é
$$R_1\ge H(X\mid Y),\qquad R_2\ge H(Y\mid X),\qquad R_1+R_2\ge H(X,Y).$$
A atingibilidade decorre do binning aleatório: cada $x^n$ e $y^n$ típico é atribuído a um bin de tamanho $2^{nR_1}$ ou $2^{nR_2}$, e a probabilidade de que os bins recebidos contenham um par falsamente conjuntamente típico tende a zero quando as três desigualdades são satisfeitas. A recíproca aplica a desigualdade de Fano e a regra da cadeia aos dois índices de bin.

## Exemplo resolvido

Suponha que duas fontes correlacionadas tenham $H(X)=3$ bits, $H(Y)=3$ bits e $I(X;Y)=1$ bit por símbolo. Então a entropia conjunta é
$$H(X,Y)=H(X)+H(Y)-I(X;Y)=3+3-1=5\text{ bits por par de símbolos}.$$
As entropias condicionais são $H(X\mid Y)=3-1=2$ bits e $H(Y\mid X)=3-1=2$ bits. As restrições de Slepian-Wolf são, portanto, $R_1\ge 2$, $R_2\ge 2$ e $R_1+R_2\ge 5$. O ponto de operação simétrico $(2{,}5;2{,}5)$ é atingível por compartilhamento de tempo entre os extremos $(2,3)$ e $(3,2)$, e a taxa total mínima é 5 bits por par de símbolos. A compressão marginal separada gastaria $3+3=6$ bits e desperdiçaria o único bit de informação mútua.

## Contraexemplo

As condições dos extremos não podem ser relaxadas tornando o outro codificador mais generoso. Se $R_2=3=H(Y)$ é suficiente para reconstruir $Y$ sem informação lateral, poder-se-ia supor que $R_1$ poderia cair abaixo de $H(X\mid Y)=2$ porque o decodificador tem muitos bits vindos do codificador 2. Mas se $R_1=1$ e $R_2=3$, então a soma $R_1+R_2=4$ está abaixo de $H(X,Y)=5$ e $R_1$ está abaixo de $H(X\mid Y)=2$, de modo que, pela recíproca, muitas sequências $X^n$ consistentes com $Y^n$ caem no mesmo bin e a decodificação falha com alta probabilidade. Taxa extra para uma fonte não pode substituir a exigência de entropia condicional sobre a outra abaixo da fronteira da região.

### Erro comum

Um erro comum é pensar que a codificação distribuída deve pagar um custo extra de taxa soma em comparação com a codificação conjunta, ou que os codificadores precisam se comunicar entre si antes de enviar seus índices de bin. Outro erro é usar apenas o limite de taxa soma $R_1+R_2\ge H(X,Y)$ e ignorar os limites condicionais $R_1\ge H(X\mid Y)$ e $R_2\ge H(Y\mid X)$, que cortam os extremos inferiores da região atingível.

## Conceitos relacionados

Esta aula se baseia em informação mútua e regras da cadeia e se conecta à capacidade do canal de acesso múltiplo por meio da dualidade do binning.
