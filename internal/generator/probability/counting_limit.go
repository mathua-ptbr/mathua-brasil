package probability

import "github.com/chuma-beep/mathua/internal/generator"

// The limit-theorem concepts are statements rather than numbers. Asking how
// many of eight drawn statements are true keeps the answer typeable while the
// explanation still states why each one holds or fails.

func rvIndependenceProblem() generator.Problem {
	pool := []probVerdict{
		{"X e Y são independentes exatamente quando P(X em A, Y em B) = P(X em A) P(Y em B) para todos os borelianos A e B", true, "esta é a definição"},
		{"Variáveis aleatórias independentes com densidade conjunta têm densidade que se fatora", true, "f_{X,Y}(x,y) = f_X(x) f_Y(y)"},
		{"Variáveis aleatórias independentes são não correlacionadas", true, "a independência faz E[XY] = E[X]E[Y]"},
		{"Covariância zero implica independência", false, "não correlacionada é mais fraco que independente"},
		{"Funções de variáveis aleatórias independentes são independentes", true, "aplicações mensuráveis preservam a independência"},
		{"Uma soma de variáveis normais independentes é normal", true, "as médias e variâncias se somam"},
		{"Os indicadores de eventos independentes são variáveis aleatórias independentes", true, "sua lei conjunta é a lei produto"},
		{"Variáveis de Bernoulli independentes têm P(X = 1, Y = 1) = p q", true, "a probabilidade conjunta se fatora"},
		{"Independência dois a dois de três variáveis implica independência mútua", false, "o produto triplo não precisa valer"},
		{"A independência é preservada ao tomar limites em distribuição", false, "a lei conjunta limite não precisa fatorar"},
		{"P(X = Y) = 0 para todo par de variáveis contínuas independentes", false, "falha quando ambas têm átomos no mesmo valor"},
		{"Variáveis independentes devem ter médias zero", false, "independência nada diz sobre localização"},
		{"Variáveis independentes devem ser identicamente distribuídas", false, "apenas a lei conjunta fatora"},
		{"Uma constante é independente de toda variável aleatória", true, "sua sigma-álgebra é trivial"},
		{"E[XY] = E[X]E[Y] sempre implica independência", false, "isto é apenas ausência de correlação"},
		{"A FDA conjunta de variáveis independentes é o produto das FDAs marginais", true, "F(x,y) = F_X(x) F_Y(y)"},
	}
	return countProbVerdicts("Quantas destas afirmações sobre independência são verdadeiras?", pool)
}

func convergenceInProbabilityProblem() generator.Problem {
	pool := []probVerdict{
		{"X_n converge para X em probabilidade quando P(|X_n - X| > eps) tende a 0 para todo eps > 0", true, "esta é a definição"},
		{"Convergência em probabilidade implica convergência em distribuição", true, "o teorema do portmanteau fornece isso"},
		{"Convergência em distribuição para uma constante implica convergência em probabilidade para essa constante", true, "o limite é determinístico"},
		{"Convergência quase certa implica convergência em probabilidade", true, "convergência pontual é mais forte"},
		{"Convergência em probabilidade implica convergência quase certa", false, "apenas uma subsequência converge quase certamente"},
		{"Convergência em média quadrática implica convergência em probabilidade", true, "desigualdade de Chebyshev"},
		{"Convergência em probabilidade implica convergência em média", false, "as variáveis não precisam ser integráveis"},
		{"O limite em probabilidade é único a menos de um conjunto nulo", true, "dois limites devem coincidir quase certamente"},
		{"O teorema do mapeamento contínuo vale para convergência em probabilidade", true, "g contínua preserva isso"},
		{"Convergência apenas em distribuição implica convergência em probabilidade", false, "é necessário um limite constante"},
		{"Toda subsequência de uma sequência que converge em probabilidade também converge em probabilidade", true, "para o mesmo limite"},
		{"A limitação em probabilidade é suficiente para a convergência", false, "sequências limitadas não precisam convergir"},
		{"Convergência em probabilidade é preservada por adição e multiplicação", true, "a álgebra dos limites vale"},
		{"Uma sequência pode convergir em probabilidade para duas constantes diferentes", false, "as constantes teriam que ser iguais"},
		{"Se X_n converge em probabilidade para X, então E[X_n] converge para E[X]", false, "é necessária integrabilidade"},
		{"A convergência em probabilidade é metrizada por d(X,Y) = E[min(1, |X-Y|)]", true, "essa métrica induz a topologia"},
	}
	return countProbVerdicts("Quantas dessas afirmações sobre convergência em probabilidade são verdadeiras?", pool)
}

func convergenceInDistributionProblem() generator.Problem {
	pool := []probVerdict{
		{"X_n converge em distribuição para X quando F_n(x) tende a F(x) em todo ponto de continuidade de F", true, "esta é a definição"},
		{"O teorema do portmanteau caracteriza a convergência em distribuição pela convergência fraca das leis", true, "as integrais de funções contínuas limitadas convergem"},
		{"A convergência em distribuição para uma constante implica convergência em probabilidade", true, "a lei limite é uma massa pontual"},
		{"A convergência em distribuição é preservada por aplicações contínuas", true, "o teorema da aplicação contínua"},
		{"O teorema de Slutsky combina limites em distribuição e em probabilidade", true, "somas, produtos e quocientes podem ser tratados"},
		{"A convergência em distribuição sempre implica convergência em probabilidade", false, "isso exige um limite constante"},
		{"A convergência em distribuição implica convergência das densidades", false, "as densidades podem não existir ou não convergir"},
		{"A convergência pontual das funções características implica convergência em distribuição", true, "o teorema da continuidade de Lévy"},
		{"O teorema central do limite é uma afirmação sobre convergência em distribuição", true, "as somas padronizadas se aproximam de uma lei normal"},
		{"A convergência em distribuição implica convergência das médias", false, "as variáveis não precisam ser uniformemente integráveis"},
		{"Uma sequência de massas pontuais em 1/n converge em distribuição para uma massa pontual em 0", true, "as funções de distribuição convergem nos pontos de continuidade"},
		{"A convergência em distribuição não é afetada pela alteração de um número finito de termos", true, "o limite depende da cauda"},
		{"Toda sequência tight tem uma subsequência convergente em distribuição", true, "o teorema de Prokhorov"},
		{"A convergência em distribuição exige que todos os momentos convirjam", false, "apenas as leis convergem"},
		{"A convergência em distribuição é equivalente à convergência de todas as esperanças de funções contínuas limitadas", true, "o teorema do portmanteau"},
		{"Uma sequência que converge em distribuição deve convergir quase certamente", false, "Skorokhod fornece um acoplamento, não a sequência original"},
	}
	return countProbVerdicts("Quantas dessas afirmações sobre convergência em distribuição são verdadeiras?", pool)
}

func almostSureProblem() generator.Problem {
	pool := []probVerdict{
		{"X_n converge para X quase certamente quando P(X_n tende a X) = 1", true, "esta é a definição"},
		{"Convergência quase certa implica convergência em probabilidade", true, "convergência em um conjunto de medida total"},
		{"A convergência em probabilidade implica convergência quase certa ao longo de uma subsequência", true, "um argumento padrão de subsequência"},
		{"Se a soma de P(|X_n - X| > eps) é finita, então X_n converge quase certamente", true, "o primeiro lema de Borel-Cantelli"},
		{"Limites quase certos são únicos a menos de conjuntos nulos", true, "dois limites coincidem quase certamente"},
		{"A convergência quase certa é preservada por aplicações contínuas", true, "avalie a aplicação ao longo da sequência convergente"},
		{"Convergência em probabilidade implica convergência quase certa", false, "a sequência completa não precisa convergir"},
		{"A convergência quase certa implica convergência em média", false, "são necessárias integrabilidade e dominância"},
		{"A convergência quase certa implica convergência das esperanças", false, "o teorema da convergência dominada precisa de uma variável dominante"},
		{"A convergência quase certa é equivalente à convergência em distribuição", false, "a convergência em distribuição é muito mais fraca"},
		{"Se X_n converge quase certamente, então toda subsequência também converge", true, "restrinja o conjunto de medida total"},
		{"A convergência quase certa exige independência das variáveis", false, "nenhuma independência é necessária"},
		{"Uma sequência que converge quase certamente deve ser limitada", false, "o limite pode ser ilimitado"},
		{"O conjunto onde uma sequência não converge pode ter probabilidade positiva", true, "quase certa permite apenas um conjunto excepcional nulo"},
		{"A convergência quase certa é metrizada pela convergência em probabilidade", false, "quase certa é estritamente mais forte"},
		{"Se X_n converge quase certamente para X, então X_n - X converge quase certamente para 0", true, "subtraia o mesmo limite"},
	}
	return countProbVerdicts("Quantas dessas afirmações sobre convergência quase certa são verdadeiras?", pool)
}

func weakLawProblem() generator.Problem {
	pool := []probVerdict{
		{"A lei fraca diz que a média amostral converge em probabilidade para a média populacional", true, "esta é a conclusão"},
		{"Variância finita e a desigualdade de Chebyshev provam a lei fraca para amostras iid", true, "Var(média) = sigma^2/n"},
		{"A lei fraca implica convergência quase certa da média amostral", false, "essa é a lei forte"},
		{"A lei fraca exige que as variáveis sejam normalmente distribuídas", false, "são necessários apenas iid e média finita"},
		{"A lei fraca de Khinchin precisa apenas de um primeiro momento finito para variáveis iid", true, "variância finita não é necessária"},
		{"A lei fraca é uma afirmação sobre convergência em probabilidade", true, "a probabilidade de um grande desvio se anula"},
		{"A média amostral converge para a média a uma taxa de 1/sqrt(n) em desvio padrão", true, "Var(média) = sigma^2/n"},
		{"A lei fraca garante que a média amostral é igual à média eventualmente", false, "ela apenas torna grandes desvios improváveis"},
		{"A lei fraca se aplica a amostras de Bernoulli com probabilidade de sucesso p", true, "a proporção amostral converge para p"},
		{"A lei fraca exige que as observações sejam independentes, mas não identicamente distribuídas em toda versão", true, "existem versões com hipóteses mais fracas"},
		{"Uma sequência com média infinita ainda satisfaz a lei fraca", false, "a média deve existir"},
		{"A lei fraca é equivalente ao teorema central do limite", false, "o TCL fornece uma taxa e uma lei limite"},
		{"A lei fraca pode ser provada truncando as variáveis", true, "o truncamento é uma técnica padrão de prova"},
		{"A lei fraca diz que a média amostral converge em distribuição para uma lei normal", false, "isso é o TCL"},
		{"A desigualdade de Chebyshev fornece um limite quantitativo na lei fraca", true, "P(|média - mu| > eps) <= sigma^2/(n eps^2)"},
		{"A lei fraca falha para variáveis aleatórias limitadas", false, "variáveis limitadas têm variância finita"},
	}
	return countProbVerdicts("Quantas dessas afirmações sobre a lei fraca dos grandes números são verdadeiras?", pool)
}

func strongLawProblem() generator.Problem {
	pool := []probVerdict{
		{"A lei forte diz que a média amostral converge quase certamente para a média populacional", true, "esta é a conclusão"},
		{"A lei forte implica a lei fraca", true, "a convergência quase certa é mais forte"},
		{"A lei fraca implica a lei forte", false, "a implicação só vai em uma direção"},
		{"A lei forte de Kolmogorov precisa apenas de um primeiro momento finito para variáveis iid", true, "variância finita não é necessária"},
		{"A lei forte exige variância finita", false, "essa é uma condição suficiente em provas simples, não necessária"},
		{"A lei forte se aplica a variáveis de Bernoulli iid", true, "a frequência empírica converge quase certamente"},
		{"A lei forte diz que a média amostral converge em distribuição", false, "ela afirma convergência quase certa"},
		{"A lei forte pode falhar quando a média é infinita", true, "a média amostral então não tem limite finito"},
		{"A lei forte vale para toda sequência de variáveis independentes", false, "são necessárias condições de identicamente distribuídas ou de momentos"},
		{"A lei forte é provada com os lemas de Borel-Cantelli", true, "probabilidades de cauda somáveis dão convergência quase certa"},
		{"A lei forte garante que a média amostral é eventualmente constante", false, "ela converge, mas não precisa se tornar constante"},
		{"A lei forte é um teorema de limite sobre médias, não sobre somas", true, "as somas crescem como n vezes a média"},
		{"A lei forte vale para variáveis iid com quarto momento finito", true, "uma condição suficiente padrão"},
		{"A lei forte diz que a distribuição empírica converge fracamente", true, "o teorema de Glivenko-Cantelli estende essa ideia"},
		{"A lei forte exige que as variáveis sejam limitadas", false, "variáveis ilimitadas com média finita são permitidas"},
		{"A lei forte e o teorema central do limite tratam das mesmas flutuações", false, "o TCL dá flutuações de 1/sqrt(n)"},
	}
	return countProbVerdicts("Quantas dessas afirmações sobre a lei forte dos grandes números são verdadeiras?", pool)
}

func borelCantelliProblem() generator.Problem {
	pool := []probVerdict{
		{"Se a soma de P(A_n) é finita então P(A_n infinitas vezes) = 0", true, "o primeiro lema de Borel-Cantelli"},
		{"Se a soma de P(A_n) diverge e os eventos são independentes então P(A_n infinitas vezes) = 1", true, "o segundo lema de Borel-Cantelli"},
		{"O segundo lema precisa de alguma hipótese de independência ou mistura", true, "a divergência sozinha não basta"},
		{"O primeiro lema exige independência", false, "vale para toda sequência de eventos"},
		{"P(A_n infinitas vezes) é a probabilidade do limsup dos eventos", true, "esta é a definição"},
		{"Uma sequência somável de probabilidades ainda pode ter infinitas ocorrências quase certamente", false, "o primeiro lema proíbe isso"},
		{"Os lemas são usados para provar a lei forte dos grandes números", true, "caudas somáveis dão convergência quase certa"},
		{"Se P(A_n) = 1/n então a soma diverge", true, "a série harmônica diverge"},
		{"Para eventos independentes com P(A_n) = 1/n, infinitos ocorrem quase certamente", true, "o segundo lema se aplica"},
		{"O primeiro lema dá um limite superior para o número esperado de ocorrências", true, "a soma das probabilidades limita a esperança"},
		{"Os lemas exigem que os eventos sejam disjuntos", false, "a disjunção é irrelevante"},
		{"Se a soma de P(A_n) converge então apenas finitos A_n ocorrem", true, "quase certamente"},
		{"O segundo lema se aplica a eventos dois a dois independentes em geral", false, "a versão padrão precisa de independência total"},
		{"Borel-Cantelli pode mostrar que uma sequência converge quase certamente", true, "controlar os eventos de cauda"},
		{"O primeiro lema diz que os eventos não podem ocorrer infinitas vezes com probabilidade positiva", true, "o limsup tem probabilidade zero"},
		{"A divergência da soma das probabilidades sempre implica infinitas ocorrências", false, "é necessária independência ou uma condição de mistura"},
	}
	return countProbVerdicts("Quantas dessas afirmações sobre os lemas de Borel-Cantelli são verdadeiras?", pool)
}

func slutskyProblem() generator.Problem {
	pool := []probVerdict{
		{"Se X_n converge em distribuição para X e Y_n converge em probabilidade para c, então X_n + Y_n converge em distribuição para X + c", true, "teorema de Slutsky"},
		{"Sob as mesmas hipóteses, X_n Y_n converge em distribuição para cX", true, "a forma de produto do teorema de Slutsky"},
		{"Se c é não nulo, então X_n / Y_n converge em distribuição para X/c", true, "a forma de razão do teorema de Slutsky"},
		{"O teorema de Slutsky não exige que as duas sequências sejam independentes", true, "o limite em probabilidade de Y_n é constante"},
		{"Slutsky combina convergência em distribuição com convergência em probabilidade", true, "esse é o seu papel"},
		{"O teorema de Slutsky exige que X_n e Y_n sejam independentes", false, "a independência não é assumida"},
		{"O teorema de Slutsky permite que Y_n convirja para uma variável aleatória não constante", false, "o limite deve ser uma constante para a forma padrão"},
		{"Se Y_n converge em probabilidade para 0, então X_n / Y_n converge em distribuição para X/0", false, "a razão pode não existir"},
		{"O teorema de Slutsky é usado para justificar a estatística t", true, "a variância amostral converge em probabilidade para sigma^2"},
		{"O teorema de Slutsky diz que X_n + Y_n converge em probabilidade", false, "a conclusão é distribucional"},
		{"Se X_n converge em distribuição e Y_n converge em probabilidade para c, então X_n Y_n converge em probabilidade para cX", false, "a convergência distribucional é a conclusão"},
		{"O teorema de Slutsky é uma consequência do teorema do mapeamento contínuo", true, "aplique o mapa (x,y) -> x + y"},
		{"O teorema de Slutsky exige médias finitas", false, "nenhum momento é necessário"},
		{"O teorema de Slutsky pode ser aplicado quando Y_n é um estimador consistente de um parâmetro", true, "consistência é convergência em probabilidade"},
		{"O teorema falha se Y_n converge em distribuição, mas não em probabilidade, para uma constante", true, "as hipóteses padrão devem valer"},
		{"O teorema de Slutsky preserva a distribuição limite sob adição de um termo que se anula", true, "um termo que tende a 0 em probabilidade não altera o limite"},
	}
	return countProbVerdicts("Quantas dessas afirmações sobre o teorema de Slutsky são verdadeiras?", pool)
}

func characteristicFunctionProblem() generator.Problem {
	pool := []probVerdict{
		{"A função característica de X é phi(t) = E[e^{itX}]", true, "esta é a definição"},
		{"Toda variável aleatória tem uma função característica", true, "a exponencial complexa é limitada"},
		{"A função característica é uniformemente contínua", true, "é uma transformada de Fourier de uma medida de probabilidade"},
		{"phi(0) = 1 para toda função característica", true, "e^0 = 1"},
		{"|phi(t)| <= 1 para todo t", true, "o módulo de uma esperança de uma variável de módulo unitário"},
		{"A função característica determina a distribuição", true, "a inversão recupera a lei"},
		{"Variáveis independentes têm funções características que se multiplicam", true, "phi_{X+Y} = phi_X phi_Y"},
		{"Uma função característica real corresponde a uma distribuição simétrica", true, "a parte imaginária se anula"},
		{"A função característica exige uma densidade", false, "toda distribuição tem uma"},
		{"Uma função característica pode exceder 1 em módulo", false, "limitada por 1"},
		{"A função característica é sempre diferenciável", false, "a diferenciabilidade depende dos momentos"},
		{"Se o k-ésimo momento é finito, então phi tem uma k-ésima derivada em 0", true, "derive sob a esperança"},
		{"A função característica é a transformada de Fourier da distribuição", true, "a menos de uma convenção de sinal"},
		{"Duas variáveis com a mesma função característica têm a mesma distribuição", true, "a unicidade segue por inversão"},
		{"A função característica de uma massa pontual em a é e^{iat}", true, "cálculo direto"},
		{"A função característica é sempre de valor real", false, "ela é complexa em geral"},
	}
	return countProbVerdicts("Quantas dessas afirmações sobre funções características são verdadeiras?", pool)
}

func characteristicSumsProblem() generator.Problem {
	pool := []probVerdict{
		{"Para X e Y independentes, phi_{X+Y} = phi_X phi_Y", true, "a esperança se fatora"},
		{"Para variáveis iid, a função característica da soma é phi^n", true, "multiplique n cópias"},
		{"A função característica de uma soma é sempre o produto das funções características", false, "a independência é necessária"},
		{"A função característica de uma variável normal é e^{i mu t - sigma^2 t^2/2}", true, "fórmula padrão"},
		{"A função característica de uma variável de Poisson é exp(lambda (e^{it} - 1))", true, "fórmula padrão"},
		{"A função característica de uma soma de normais independentes é normal", true, "multiplique as exponenciais"},
		{"A convolução de densidades corresponde à multiplicação de funções características", true, "A transformada de Fourier transforma convolução em produto"},
		{"A função característica de X + c é e^{ict} phi_X(t)", true, "um deslocamento multiplica por uma fase"},
		{"A função característica de -X é o conjugado complexo de phi_X", true, "conjugue a exponencial"},
		{"O produto de duas funções características não precisa ser uma função característica", false, "é a função característica da soma de cópias independentes"},
		{"A função característica de uma soma de Cauchy é o produto dos fatores", true, "a independência fornece o produto"},
		{"A função característica de uma soma é a soma das funções características", false, "não é assim que as transformadas de Fourier se comportam"},
		{"Se X e Y são independentes, então phi_{X-Y} = phi_X conjugado(phi_Y)", true, "aplique as regras de deslocamento e conjugação"},
		{"A função característica de uma média é phi(t/n)^n", true, "escale a soma"},
		{"A independência é irrelevante para funções características de somas", false, "a fórmula do produto precisa disso"},
		{"A função característica de uma soma de indicadoras independentes é um produto de fatores de Bernoulli", true, "cada fator é 1 - p + p e^{it}"},
	}
	return countProbVerdicts("Quantas dessas afirmações sobre funções características de somas são verdadeiras?", pool)
}

func continuityTheoremProblem() generator.Problem {
	pool := []probVerdict{
		{"Se as funções características convergem pontualmente para uma função contínua em 0, então as leis convergem fracamente", true, "o teorema da continuidade de Lévy"},
		{"A convergência fraca de leis implica convergência pontual das funções características", true, "funções de teste contínuas e limitadas"},
		{"A função limite deve ser contínua em 0 para o teorema se aplicar", true, "caso contrário, massa pode escapar"},
		{"Um limite pontual de funções características que é contínuo em 0 é ele próprio uma função característica", true, "o limite é a transformada da lei limite"},
		{"O teorema da continuidade é usado para provar o teorema central do limite", true, "convirja as funções características para e^{-t^2/2}"},
		{"A convergência pontual das funções características é suficiente mesmo se o limite for descontínuo em 0", false, "massa pode escapar para o infinito"},
		{"O teorema da continuidade exige que as distribuições tenham densidades", false, "nenhuma densidade é necessária"},
		{"O teorema dá uma correspondência biunívoca entre leis e funções características", true, "unicidade mais inversão"},
		{"A convergência das funções características em um único ponto implica convergência fraca", false, "é necessária convergência pontual em todo o R"},
		{"O teorema é um caso especial do teorema de Prokhorov", true, "a tensão segue da continuidade em 0"},
		{"O teorema da continuidade diz que convergência em probabilidade é equivalente à convergência de funções características", false, "ele caracteriza a convergência fraca"},
		{"Se a função característica limite é contínua em 0, então a sequência é tensa", true, "critério de tensão de Levy"},
		{"O teorema pode falhar se a função limite não for contínua em 0", true, "massas pontuais podem se deslocar para o infinito"},
		{"O teorema da continuidade exige médias finitas", false, "nenhum momento é necessário"},
		{"A função característica do limite é o limite pontual das funções características", true, "esta é a conclusão"},
		{"Convergência fraca e convergência pontual das funções características são equivalentes", true, "Teorema de Lévy em ambas as direções"},
	}
	return countProbVerdicts("Quantas dessas afirmações sobre o teorema da continuidade são verdadeiras?", pool)
}

func characteristicCLTProblem() generator.Problem {
	pool := []probVerdict{
		{"A função característica da soma padronizada tende a e^{-t^2/2}", true, "esta é a prova de Fourier do TCL"},
		{"A função característica limite e^{-t^2/2} pertence a uma variável normal padrão", true, "transformação normal padrão"},
		{"O TCL exige variáveis iid com variância finita", true, "as hipóteses clássicas"},
		{"A prova por função característica expande log phi próximo de 0", true, "uma expansão de Taylor fornece o termo quadrático"},
		{"O TCL diz que a soma padronizada converge em distribuição para N(0,1)", true, "esta é a conclusão"},
		{"O TCL exige que as variáveis sejam normais", false, "apenas o limite é normal"},
		{"O TCL fornece convergência quase certa da soma padronizada", false, "a convergência é em distribuição"},
		{"A condição de Lindeberg fornece um TCL para arranjos triangulares", true, "ela substitui a distribuição idêntica"},
		{"A função característica da média tende a um limite degenerado sem padronização", true, "a lei dos grandes números"},
		{"O TCL precisa de quartos momentos finitos", false, "variância finita é suficiente"},
		{"A prova por função característica usa o teorema da continuidade", true, "convergência pontual mais continuidade em 0"},
		{"O TCL implica a lei fraca dos grandes números", true, "convergência em distribuição para uma constante dá convergência em probabilidade"},
		{"O TCL se aplica a somas de variáveis independentes mas não identicamente distribuídas sob certas condições", true, "Lindeberg-Feller"},
		{"A soma padronizada tem variância 1 no limite", true, "o limite normal tem variância unitária"},
		{"O TCL diz que a função característica da soma converge pontualmente para 1", false, "após a padronização o limite é e^{-t^2/2}"},
		{"O TCL pode falhar quando a variância é infinita", true, "leis estáveis podem substituir o limite normal"},
	}
	return countProbVerdicts("Quantas dessas afirmações sobre a prova por função característica do TCL são verdadeiras?", pool)
}

func martingaleProblem() generator.Problem {
	pool := []probVerdict{
		{"Um martingal satisfaz E[X_{n+1} | F_n] = X_n", true, "esta é a definição"},
		{"Um martingal modela um jogo justo", true, "o valor esperado seguinte é igual ao valor atual"},
		{"Um submartingal satisfaz E[X_{n+1} | F_n] >= X_n", true, "a definição de submartingal"},
		{"Um supermartingal satisfaz E[X_{n+1} | F_n] <= X_n", true, "a definição de supermartingal"},
		{"Todo martingal é um submartingal", false, "a igualdade é um caso especial, não o geral"},
		{"A parada opcional vale para todo martingal e todo tempo de parada", false, "são necessárias condições de integrabilidade ou limitação"},
		{"Um martingal tem esperança constante", true, "E[X_n] = E[X_0] quando integrável"},
		{"Um martingal deve ser uma sequência de variáveis independentes", false, "apenas as esperanças condicionais são restringidas"},
		{"Somas de variáveis independentes de média zero formam um martingal", true, "as somas parciais têm a propriedade de martingal"},
		{"Um martingal pode ser ilimitado", true, "a integrabilidade não garante limitação"},
		{"A desigualdade de martingal de Doob limita probabilidades de cauda", true, "ela controla os máximos pelo momento final"},
		{"Todo martingal converge quase certamente", false, "a convergência exige hipóteses adicionais"},
		{"Um martingal não negativo converge quase certamente", true, "o teorema da convergência de martingais"},
		{"A propriedade de martingal é preservada sob parada", true, "o processo parado é um martingal"},
		{"Uma sequência de diferenças de martingal tem média condicional zero", true, "esta é a forma dos incrementos"},
		{"Um martingal deve ter espaço de estados finito", false, "os espaços de estados podem ser gerais"},
	}
	return countProbVerdicts("Quantas dessas afirmações sobre martingais são verdadeiras?", pool)
}
