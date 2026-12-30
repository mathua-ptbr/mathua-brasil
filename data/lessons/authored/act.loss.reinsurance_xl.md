# Resseguro de quota-parte e excesso de danos

O resseguro transfere parte do risco de uma seguradora para uma resseguradora. Os tratados de quota-parte cedem uma porcentagem fixa de cada sinistro, enquanto os tratados de excesso de danos cedem as perdas acima de um ponto de retenção até um limite de cobertura. A combinação dos dois cria uma quota-parte de uma camada de excesso. A perda esperada da resseguradora e a recuperação decorrem diretamente das funções de pagamento e da distribuição de severidade.

## Perda esperada da resseguradora em quota-parte

Em um tratado de quota-parte, a resseguradora assume a fração $q$ de cada perda, de modo que, para a perda agregada bruta $S$, o pagamento da resseguradora é $qS$ e sua perda esperada é $q\mathrm{E}[S]$. A seguradora primária retém $(1-q)\mathrm{E}[S]$. Com perda bruta esperada $\mathrm{E}[S]=500{,}000$ e porcentagem de cessão $q=0.30$, a perda esperada da resseguradora é $0.30(500{,}000)=150{,}000$ e a seguradora retém $350{,}000$. A quota-parte reduz a volatilidade em proporção direta à parcela retida, pois tanto a perda esperada quanto a variância são escalonadas por $(1-q)$ e $(1-q)^2$, respectivamente.

## Recuperação esperada de uma camada de excesso de danos

Um tratado de excesso de danos com retenção $a$ e limite de cobertura $L$ faz a resseguradora pagar $Y=\min((X-a)_+,L)$ por perda. Para severidade bruta exponencial com média $\theta$, o pagamento esperado por perda é $\theta(e^{-a/\theta}-e^{-(a+L)/\theta})$. Com $n$ perdas esperadas, a recuperação agregada esperada é $n\theta(e^{-a/\theta}-e^{-(a+L)/\theta})$. Com $n=100$, $\theta=1{,}000$, $a=200$ e $L=500$, a recuperação esperada por perda é $1{,}000(e^{-0.2}-e^{-0.7})=1{,}000(0.818731-0.496585)=322.15$, logo a recuperação agregada é $32{,}214.54$.

## Quota-parte cedida sobre uma camada de excesso de danos

Quando uma resseguradora de quota-parte também assume a fração $q$ de uma camada de excesso de danos, o pagamento esperado é escalonado por $q$: $\mathrm{E}[Y_{\text{quota-XL}}]=q\theta(e^{-a/\theta}-e^{-(a+L)/\theta})$ para uma perda exponencial. Com $\theta=1{,}000$, $a=200$, $L=500$ e $q=0.25$, isso é $0.25(322.1455)=80.54$. Programas mais complexos podem empilhar vários tratados de excesso ou aplicar a quota-parte após a recuperação de excesso; os valores esperados se somam ou se multiplicam linearmente conforme a ordem dos contratos, mas a variância depende da dependência entre as camadas.

## Definição e notação

Para a perda bruta $X$ e a perda agregada $S$, um tratado de quota-parte com fração de cessão $q\in[0,1]$ define o pagamento da resseguradora $Y_{\text{QS}}=qS$ e a perda esperada $q\mathrm{E}[S]$. Um tratado de excesso de danos com retenção $a\ge0$ e limite de cobertura $L\ge0$ define o pagamento da resseguradora por perda $Y_{\text{XL}}=\min((X-a)_+,L)$. Para severidade exponencial com média $\theta>0$, $\mathrm{E}[Y_{\text{XL}}]=\theta(e^{-a/\theta}-e^{-(a+L)/\theta})$. Uma quota-parte aplicada à camada XL multiplica essa esperança por $q$. Todas as esperanças exigem parâmetros não negativos e médias finitas.

## Hipóteses e escopo

- O tratado de resseguro se aplica a cada perda separadamente, a menos que seja explicitamente um tratado agregado, e as perdas são i.i.d. ou a contagem esperada é dada.
- A porcentagem de cessão da quota-parte $q$ está entre zero e um, e a seguradora primária retém a parcela complementar.
- A retenção $a$ e o limite $L$ do excesso de danos são não negativos e a cobertura responde à camada de $a$ a $a+L$.
- A recuperação agregada esperada é igual à contagem esperada de perdas vezes a recuperação esperada por perda quando a contagem de sinistros é independente da severidade.

## Dedução

Para a quota-parte, a linearidade da esperança fornece imediatamente $\mathrm{E}[qS]=q\mathrm{E}[S]$. Para o excesso de danos, escreva o pagamento da camada como $(X-a)_+-(X-a-L)_+$, pois o pagamento cresce um para um acima de $a$ até que a perda atinja $a+L$ e então permanece em $L$. Tomando as esperanças para severidade exponencial, obtém-se $\theta e^{-a/\theta}-\theta e^{-(a+L)/\theta}=\theta(e^{-a/\theta}-e^{-(a+L)/\theta})$. Multiplicando pela contagem esperada de sinistros $n$, obtém-se a recuperação agregada esperada por linearidade. Aplicar uma quota-parte por cima multiplica a parcela do ressegurador de cada pagamento da camada por $q$, portanto escala a esperança por $q$.

## Exemplo resolvido

Tome a perda agregada bruta esperada $500{,}000$ e a quota-parte $q=0.30$. A perda esperada da resseguradora é $0.30(500{,}000)=150{,}000$ e a esperança retida pela seguradora é $350{,}000$. Para um tratado de excesso de danos sobre $n=100$ perdas exponenciais com $\theta=1{,}000$, $a=200$ e $L=500$, a recuperação esperada por perda é $1{,}000(e^{-0.2}-e^{-0.7})=1{,}000(0.818731-0.496585)=322.15$, e a recuperação agregada esperada é $100(322.15)=32{,}214.56$. Com uma quota-parte $q=0.25$ cedida sobre essa camada de excesso, a recuperação esperada por perda passa a ser $0.25(322.15)=80.54$. Como verificação, quando $L\to\infty$, a recuperação esperada da XL se aproxima do pagamento de franquia ordinária $\theta e^{-a/\theta}=818.73$.

## Contraexemplo

As fórmulas de recuperação esperada do excesso de danos falham se as perdas não forem independentes entre os sinistros ou se o tratado for agregado em vez de por perda. Para um tratado de stop-loss agregado, a recuperação depende de $\sum X_i$ em relação a uma retenção agregada, e a esperança por perda $n\theta(e^{-a/\theta}-e^{-(a+L)/\theta})$ não é a esperança agregada. Outra limitação é aplicar uma quota-parte a uma camada quando a quota-parte se aplica antes do cálculo do excesso; a ordem dos contratos importa se a quota-parte altera a perda subjacente repassada à camada XL, pois $q\min((X-a)_+,L)$ não é igual a $\min((qX-a)_+,L)$ em geral. Por fim, se a severidade não for exponencial, a fórmula da camada sem memória deve ser substituída pela diferença geral das esperanças de stop-loss.

## Erro comum

Um erro comum é subtrair a retenção do limite ou confundir o limite de cobertura com o ponto de esgotamento. Na fórmula $\theta(e^{-a/\theta}-e^{-(a+L)/\theta})$, $L$ é a largura da camada medida a partir da retenção $a$, não o ponto de esgotamento $a+L$. Outro erro é multiplicar pela contagem esperada de sinistros após calcular a recuperação esperada por perda, mas então também usar a perda agregada esperada como se fosse por perda; as unidades devem ser consistentes. Por fim, na quota-parte, os estudantes às vezes aplicam $q$ ao lucro ou à despesa em vez da perda; a fração de cessão multiplica o pagamento da perda e a perda esperada, não a porcentagem de retenção.

## Conceitos relacionados

Esta lição se baseia em Limites de apólice, cosseguro e valor esperado limitado e Aditividade e afinamento de Poisson composto. Ela fornece a base para Resseguro de stop-loss agregado e caudas pesadas.
