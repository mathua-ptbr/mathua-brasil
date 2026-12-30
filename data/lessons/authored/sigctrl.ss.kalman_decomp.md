# Realizações mínimas e decomposição de Kalman

Uma realização é mínima quando nenhum estado é simultaneamente incontrolável e não observável, de modo que sua dimensão é igual ao grau da função de transferência após o cancelamento de polos e zeros. A decomposição de Kalman organiza qualquer realização em quatro blocos invariantes, dependendo da controlabilidade e da observabilidade. Identificar modos ocultos é essencial para evitar controladores desnecessariamente grandes e para compreender a estabilidade interna em contraste com o cancelamento entrada-saída.

## Definição

Uma realização em espaço de estados $(A,B,C,D)$ de uma matriz de transferência é mínima quando nenhum comportamento entrada-saída pode ser realizado com menos estados, equivalentemente quando $(A,B)$ é controlável e $(A,C)$ é observável. O grau de McMillan é a ordem da realização mínima, igual ao grau do denominador após cancelar fatores comuns do numerador e do denominador em funções de transferência escalares. A decomposição de Kalman aplica uma transformação de similaridade que separa o espaço de estados em quatro partes invariantes: controlável e observável, controlável e não observável, incontrolável e observável e incontrolável e não observável. Apenas o bloco controlável e observável contribui para a função de transferência; sua dimensão é a ordem mínima.

## Cancelamento de polos e zeros e ordem mínima

Para uma função de transferência escalar escrita na forma fatorada com fatores repetidos, fatores comuns do numerador e do denominador se cancelam antes de determinar a ordem. Por exemplo, $H(s)=\frac{(s+a)^m}{(s+a)^k(s+b)^l}$ com $m<k$ e $a,b$ positivos e distintos reduz-se ao grau do denominador $(k-m)+l$. Cada fator do denominador não cancelado contribui com um polo e, portanto, com um estado para a realização mínima. Fatores que se cancelam correspondem a modos que são incontroláveis, não observáveis ou ambos.

## Blocos da decomposição de Kalman

A decomposição de Kalman organiza o estado em quatro subsistemas: modos que são simultaneamente controláveis e observáveis, apenas controláveis, apenas observáveis e nem um nem outro. O subespaço controlável tem dimensão igual ao posto da matriz de controlabilidade, enquanto o subespaço não observável tem dimensão $n$ menos o posto da matriz de observabilidade. A função de transferência não tem polos nem resíduos provenientes dos três blocos não mínimos, embora a estabilidade interna ainda exija a verificação de suas dinâmicas.

## Modos diagonais e estados ocultos

Para uma realização diagonal com autovalores distintos, cada modo $i$ é controlável quando a entrada correspondente $b_i$ é não nula e observável quando a saída correspondente $c_i$ é não nula. O resíduo do modo $i$ na função de transferência é proporcional a $b_ic_i$. Um modo desaparece do mapa entrada-saída se qualquer uma das entradas for nula, de modo que a ordem da realização mínima conta os índices para os quais tanto $b_i$ quanto $c_i$ são não nulos.

## Dedução

Uma transformação de similaridade pode escolher uma base adaptada aos subespaços invariantes de estados controláveis e não observáveis. Nessa base, as matrizes tornam-se triangulares em blocos ou diagonais em blocos, e a função de transferência $C(sI-A)^{-1}B$ seleciona apenas os caminhos que começam na parte controlável (para receber entrada) e alcançam a parte observável (para produzir saída). Qualquer fator comum $(s+\lambda)^m$ que se cancela do numerador e do denominador remove um modo não observável ou incontrolável em $-\lambda$, reduzindo a ordem mínima em $m$. Para sistemas diagonais, a resolvente tem entradas $b_ic_i/(s-\lambda_i)$, tornando explícita a condição de visibilidade.

## Exemplo resolvido

Para $H(s)=\frac{(s+2)^1}{(s+2)^3(s+5)^2}$, cancelar um fator de $(s+2)$ deixa um denominador de grau $(3-1)+2=4$, de modo que a ordem da realização mínima é 4. Para um sistema com $n=7$ estados e posto da matriz de observabilidade $r=2$, o subespaço não observável tem dimensão $7-2=5$. Para uma realização diagonal de quatro modos com $B=[1,0,2,3]^T$ e $C=[4,5,0,2]$, os modos um e quatro têm ambas as entradas não nulas, enquanto os modos dois e três têm cada um uma entrada nula, resultando em ordem mínima 2.

## Contraexemplo

A realização de dois estados $A=\operatorname{diag}(-1,-2)$, $B=[1,0]^T$, $C=[1,0]$ não é mínima, ainda que ambas as matrizes sejam simples. Sua função de transferência é $H(s)=1/(s+1)$ porque o modo em $-2$ tem acoplamento de entrada e de saída nulos. A dimensão do estado é dois, enquanto a ordem mínima é um; ignorar o modo oculto superestima a ordem dinâmica e pode esconder um modo interno instável que nunca aparece nos testes de entrada-saída.

### Erro comum

Um erro comum é igualar a dimensão do estado à ordem da função de transferência sem verificar o cancelamento de polos e zeros ou ambos os testes de posto. Outro é supor que um modo cancelado é inofensivo em todos os sentidos; um modo instável oculto cancelado por uma direção não observável ainda pode divergir internamente e destruir uma implementação física. Verifique sempre tanto a controlabilidade quanto a observabilidade e confira a estabilidade interna separadamente.

## Conceitos relacionados

Esta aula baseia-se no teste de posto de controlabilidade de Kalman e na gramiana e no teste de posto de observabilidade e dualidade. Ela prepara para realimentação de estados e alocação de polos de Ackermann, observadores de estado de Luenberger e erro de estimação e realimentação de saída e o princípio da separação.
