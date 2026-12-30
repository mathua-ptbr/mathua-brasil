# Números aleatórios comuns e variáveis antitéticas

As técnicas de redução de variância melhoram a precisão da simulação sem aumentar o tamanho da amostra. Os números aleatórios comuns (CRN, do inglês *common random numbers*) usam os mesmos sorteios aleatórios subjacentes em cenários alternativos do sistema, de modo que as diferenças entre cenários tenham variância menor quando as respostas são positivamente correlacionadas. As variáveis antitéticas emparelham deliberadamente cada sorteio uniforme $U$ com $1-U$ para induzir correlação negativa entre respostas emparelhadas e reduzir a variância de sua média. Ambas as técnicas dependem da estrutura de correlação estatística e podem ser analisadas por meio de covariâncias.

## Definição e notação

Sejam $X$ e $Y$ duas variáveis de resposta de execuções de simulação emparelhadas, cada uma com variância $v$ e correlação $\rho$. A variância da diferença é
$$\operatorname{Var}(X - Y) = \operatorname{Var}(X) + \operatorname{Var}(Y) - 2\operatorname{Cov}(X,Y) = 2v(1 - \rho).$$
Quando $\rho > 0$, o CRN reduz a variância da diferença estimada em relação a execuções independentes, nas quais $\rho = 0$ e a variância é $2v$. Por si só, ele não reduz a variância de cada resposta individual.

Para as variáveis antitéticas, um par consiste em $X_1 = f(U)$ e $X_2 = f(1-U)$, cada um com variância $v$ e correlação negativa $\rho < 0$. Seja $r = -\rho \in (0,1)$ o módulo da correlação, de modo que $\rho = -r$. A variância da média do par $\bar X_{\text{par}} = (X_1+X_2)/2$ é
$$\operatorname{Var}(\bar X_{\text{par}}) = \frac{2v + 2\rho v}{4} = \frac{v(1-\rho)}{2} = \frac{v(1-r)}{2}.$$
Se o módulo da correlação for dado em porcentagem como $m$, então $r = m/100$ e a variância da média do par é $v(1 - m/100)/2$.

Para $N$ pares antitéticos independentes, a média amostral sobre todos os $2N$ resultados tem variância $v(1-r)/(2N)$ e erro padrão
$$\mathrm{SE} = \sqrt{\frac{v(1-r)}{2N}}.$$

## Hipóteses e dedução

O CRN pressupõe que os mesmos números aleatórios possam ser acoplados de forma consistente entre cenários, de modo que as funções de resposta das entradas uniformes sejam monótonas em direções compatíveis ou, de outro modo, positivamente correlacionadas. Pressupõe que as execuções emparelhadas usem condições experimentais idênticas, exceto pelo fator sendo comparado. O CRN fornece uma estimativa não viesada da diferença independentemente da correlação, mas a correlação controla a variância. As variáveis antitéticas pressupõem que a resposta $f(U)$ seja uma função monótona de $U$, pois então $f(U)$ e $f(1-U)$ são negativamente correlacionadas para muitas funções de resposta comuns. Se a resposta for simétrica ou não monótona, a correlação antitética pode ser nula ou positiva.

A identidade da variância da diferença decorre da bilinearidade da covariância e de variâncias iguais $v$. De modo mais geral, $\operatorname{Var}(aX+bY)$ se expande como $a^2v + b^2v + 2ab\rho v$. Para $a=1,b=-1$, isso é $2v(1-\rho)$, minimizado quando $\rho$ está próximo de um. Os números aleatórios comuns acoplam $X$ e $Y$ por meio dos mesmos uniformes, de modo que respostas monótonas aos mesmos uniformes produzem correlação positiva e reduzem a variância da diferença. É por isso que o CRN é usado para comparar projetos ou políticas alternativas, e não para estimar um único nível.

Para as variáveis antitéticas, a média do par tem variância $(v+v+2\rho v)/4 = v(1+\rho)/2$. Quando a resposta é crescente em $U$, $f(U)$ e $f(1-U)$ se movem em sentidos opostos à medida que $U$ varia, de modo que $\rho < 0$ e $1+\rho < 1$, reduzindo a variância em relação à média de dois sorteios independentes, cuja variância seria $v/2$. A média de $N$ pares independentes divide a variância da média do par por $N$, resultando em $v(1+\rho)/(2N)$. Se $r = -\rho$, então $1+\rho = 1-r$, o que corresponde à forma padrão $v(1-r)/(2N)$. Se a resposta for não monótona ou simétrica em torno de $1/2$, $f(U)$ e $f(1-U)$ podem ser iguais ou positivamente correlacionadas e nenhuma redução de variância ocorre.

## Algoritmo e exemplo resolvido

Para o CRN, acople as simulações usando o mesmo fluxo de uniformes para eventos ou períodos de tempo correspondentes em ambos os sistemas, calcule a resposta $X$ no cenário A e $Y$ no cenário B para cada replicação e, em seguida, estime a diferença média e sua variância a partir das diferenças emparelhadas $D_k = X_k - Y_k$. Para as variáveis antitéticas, em cada replicação sorteie $U$, calcule $X_1 = f(U)$ e $X_2 = f(1-U)$ ou, de forma equivalente, gere um uniforme e use seu complemento na segunda execução, forme a média do par e faça a média sobre $N$ pares independentes. Estime o erro padrão a partir das médias dos pares.

Exemplo resolvido. Para médias de pares antitéticos, suponha que cada resultado tenha variância $v = 100$ e que a correlação do par seja $\rho = -0{,}60$ (ou seja, módulo da correlação 0,60). A variância da média do par é
$$\operatorname{Var}(\bar X_{\text{par}}) = \frac{v(1-r)}{2} = \frac{100(1 - 0{,}60)}{2} = \frac{40}{2} = 20{,}00.$$
Isso é menor que a variância da média independente $v/2 = 50$, o que mostra a redução de variância.

Para a variância da diferença com CRN, suponha que cada resposta tenha variância $v = 50$ e que a correlação positiva decorrente dos números aleatórios compartilhados seja $\rho = 0{,}80$. A variância de $X - Y$ é
$$\operatorname{Var}(X - Y) = 2v(1-\rho) = 2 \times 50 \times (1 - 0{,}80) = 100 \times 0{,}20 = 20{,}00.$$
Execuções independentes com $\rho = 0$ teriam variância da diferença igual a 100.

Para o erro padrão com $N = 25$ pares antitéticos independentes, $v = 100$ e módulo da correlação $r = 0{,}60$, a variância da média do par é $100(1-0{,}60)/2 = 20$ e o erro padrão da média de 25 pares é
$$\mathrm{SE} = \sqrt{\frac{v(1-r)}{2N}} = \sqrt{\frac{100 \times 0{,}40}{50}} = \sqrt{0{,}80} \approx 0{,}8944.$$

## Contraexemplo

As variáveis antitéticas podem não reduzir a variância quando a função de resposta não é monótona. Considere estimar $E[U(1-U)] = 1/6$ com $f(U) = U(1-U)$. Como $f(1-U) = (1-U)U = f(U)$, o par antitético é idêntico, a correlação é $+1$ em vez de negativa e a média do par tem variância igual à variância de um único resultado, sem melhoria. Em geral, para respostas simétricas em torno de $1/2$, o emparelhamento antitético dá correlação positiva perfeita e não pode reduzir a variância; para algumas funções não monótonas, pode até aumentar a variância em relação à amostragem independente.

Um segundo contraexemplo é usar o CRN quando as respostas dos dois cenários são negativamente correlacionadas nas entradas aleatórias. Suponha comparar dois sistemas em que um aumento em um sorteio aleatório comum aumenta a saída no sistema A, mas diminui a saída no sistema B. Então o CRN induz correlação negativa entre $X$ e $Y$ e variância da diferença $2v(1-\rho) > 2v$, o que é pior que a amostragem independente. O CRN deve ser usado quando as direções monótonas coincidem, e a análise emparelhada deve verificar o sinal da correlação.

## Erros comuns

Os estudantes frequentemente escrevem a variância da média do par antitético como $v(1+\rho)/2$ com $\rho$ tomado como um módulo de correlação positivo, em vez do coeficiente de correlação negativo real. Se a correlação for dada como 0,60 negativa, então $\rho = -0{,}60$ e $1+\rho = 0{,}40$. Usar $1+0{,}60 = 1{,}60$ sugere incorretamente um aumento de variância.

Outro erro é usar o CRN para estimar cada cenário separadamente e supor que cada estimador individual tem variância reduzida; o CRN reduz a variância das diferenças, não necessariamente das médias marginais. Na amostragem antitética, os estudantes emparelham $U$ consigo mesmo ou esquecem a independência entre os pares, subestimando o erro padrão. Por fim, dividir por $N$ quando há $2N$ observações totais, mas apenas $N$ pares independentes, é um erro sutil de contabilidade; quando as médias dos pares são tratadas como as $N$ unidades independentes, a variância é dividida por $N$ após o cálculo da variância da média do par.

## Conceitos relacionados

Os números aleatórios comuns e as variáveis antitéticas são métodos de redução de variância construídos sobre identidades de covariância e amostragem por transformação inversa. Eles se conectam às variáveis de controle e à amostragem estratificada como outras técnicas de redução de variância em simulação de Monte Carlo e exigem uma análise cuidadosa dos resultados para estimar corretamente os erros padrão.
