# Canais binário simétrico e binário com apagamento

O canal binário simétrico corrompe bits por meio de inversões aleatórias, enquanto o canal binário com apagamento ou entrega um bit perfeitamente ou o marca como apagado. Suas capacidades têm formas fechadas exatas que revelam como a localização da incerteza afeta a comunicação confiável.

## Capacidade do canal binário simétrico

Um canal binário simétrico com probabilidade de cruzamento $\epsilon\in[0,1]$ emite o bit transmitido com probabilidade $1-\epsilon$ e seu complemento com probabilidade $\epsilon$. Sua capacidade em bits por uso é
$$C_{\mathrm{BSC}}(\epsilon)=1-h_2(\epsilon),$$
atingida pela distribuição de entrada uniforme. A demonstração avalia $I(X;Y)=H(Y)-H(Y\mid X)$: para qualquer entrada, $H(Y\mid X)=h_2(\epsilon)$ é fixo e $H(Y)\le 1$ com igualdade quando a saída é uniforme, o que a entrada uniforme atinge. A capacidade é zero em $\epsilon=1/2$ e tende a um quando $\epsilon\to 0$ ou $\epsilon\to1$.

## Capacidade do canal binário com apagamento

Um canal binário com apagamento tem entrada $\{0,1\}$ e saída $\{0,1,e\}$ e apaga o símbolo de entrada com probabilidade $\epsilon$. Sua capacidade é
$$C_{\mathrm{BEC}}(\epsilon)=1-\epsilon\text{ bits por uso}.$$
A entrada uniforme dá distribuição de saída $(1-\epsilon)/2$ em cada um de 0 e 1 e $\epsilon$ no símbolo de apagamento, resultando na capacidade $1-\epsilon$. Para a cota superior, revele as posições apagadas ao receptor como informação lateral de um gênio; condicionado ao padrão de apagamento, cada posição não apagada carrega no máximo um bit e cada posição apagada não carrega informação alguma, de modo que a informação mútua condicional é no máximo o número esperado de posições não apagadas $(1-\epsilon)n$.

## Comparando canais de apagamento e de erro

Apagamentos são mais fáceis do que erros porque o receptor sabe onde a incerteza ocorreu. Para o mesmo parâmetro $\epsilon\in[0,1/2]$ a diferença de capacidade é
$$C_{\mathrm{BEC}}(\epsilon)-C_{\mathrm{BSC}}(\epsilon)=(1-\epsilon)-(1-h_2(\epsilon))=h_2(\epsilon)-\epsilon\ge 0.$$
Em $\epsilon=1/4$ o BEC entrega 0,75 bits por uso enquanto o BSC entrega 0,188722 bits por uso, uma diferença de 0,561278 bits. Em $\epsilon=1/2$ a capacidade do BSC é zero enquanto o BEC ainda envia 0,5 bit por uso.

## Dedução

Para um canal binário simétrico com cruzamento $\epsilon$, $H(Y\mid X)=h_2(\epsilon)$ é independente da lei de entrada, então $I(X;Y)=H(Y)-h_2(\epsilon)\le 1-h_2(\epsilon)$ porque $H(Y)\le 1$. A entrada uniforme torna $Y$ uniforme e atinge a igualdade, dando $C_{\mathrm{BSC}}(\epsilon)=1-h_2(\epsilon)$. Para o canal binário com apagamento, revelar as posições apagadas limita a informação a $(1-\epsilon)n$ bits, e a entrada uniforme atinge $C_{\mathrm{BEC}}(\epsilon)=1-\epsilon$; subtraindo, obtém-se a diferença $h_2(\epsilon)-\epsilon\ge 0$.

## Exemplo resolvido

Tome $\epsilon=1/4$. Para o BSC a entropia binária é $h_2(1/4)=0,811278$ bits, então a capacidade é $1-0,811278=0,188722$ bits por uso. Para o BEC a capacidade é $1-1/4=0,75$ bits por uso. A diferença é $0,75-0,188722=0,561278$ bits. Como verificação, a fórmula da capacidade do BEC em $\epsilon=1/2$ dá 0,5 bit por uso enquanto a capacidade do BSC em $\epsilon=1/2$ é $1-h_2(1/2)=0$, consistente com uma saída que se torna independente da entrada quando todo bit tem igual probabilidade de ser invertido.

## Contraexemplo

A capacidade do BEC não é $1-h_2(\epsilon)$. Em $\epsilon=1/4$ essa fórmula equivocada daria 0,188722 bits em vez dos verdadeiros 0,75 bits. O canal com apagamento tem entropia de saída no máximo $h_2(\epsilon)+(1-\epsilon)$ e seu símbolo de apagamento é determinístico dado o evento de apagamento, de modo que a incerteza está concentrada em uma posição conhecida em vez de em inversões indetectáveis.

### Erro comum

Um erro comum é tratar apagamentos como erros e substituir $\epsilon$ na fórmula do BSC, ou aplicar a fórmula do BEC a um canal em que os bits corrompidos não são sinalizados. Outro erro é acreditar que a capacidade é negativa para $\epsilon>1/2$ no BSC; inverter os rótulos da saída reduz $\epsilon$ a $1-\epsilon$ e restaura a mesma capacidade $1-h_2(\epsilon)$.

## Conceitos relacionados

Esta aula se baseia em canais discretos sem memória e leva à capacidade de canal geral, canais simétricos e invariância sob realimentação.
