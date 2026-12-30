package calculus

import "github.com/chuma-beep/mathua/internal/generator"

func integralStrategyProblem() generator.Problem {
	return countCalcVerdicts("Quantas dessas integrais pedem o método indicado?", []calcVerdict{
		{"A integral de x e^(x^2) dx pede a substituição u = x^2", true, "a derivada de x^2 fornece o fator x"},
		{"A integral de x/(x^2+1) dx pede a substituição u = x^2+1", true, "o numerador é metade da derivada do denominador"},
		{"A integral de 1/(x^2+9) dx pede um arco tangente", true, "ela corresponde à forma 1/(x^2+a^2)"},
		{"A integral de sqrt(9-x^2) dx pede x = 3 sin t", true, "o radical se torna 3 cos t"},
		{"A integral de x^2/(x+1) dx pede divisão de polinômios primeiro", true, "o grau do numerador excede o grau do denominador"},
		{"A integral de 1/(x^2-1) dx pede frações parciais", true, "o denominador se fatora como (x-1)(x+1)"},
		{"A integral de x ln x dx pede integração por partes", true, "derivar ln x simplifica a expressão"},
		{"A integral de sin^3 x cos^2 x dx pede uma reescrita pitagórica", true, "uma potência ímpar do seno deixa um fator para o diferencial"},
		{"A integral de x e^(x^2) dx pede frações parciais", false, "não há denominador racional para separar"},
		{"A integral de x/(x^2+1) dx pede uma substituição trigonométrica", false, "a substituição resolve diretamente"},
		{"A integral de 1/(x^2+9) dx pede divisão de polinômios", false, "o numerador já tem grau menor"},
		{"A integral de sqrt(9-x^2) dx pede frações parciais", false, "o integrando não é racional"},
		{"A integral de x^2/(x+1) dx pede uma substituição trigonométrica", false, "a divisão reduz a um polinômio mais uma fração simples"},
		{"A integral de 1/(x^2-1) dx pede integração por partes", false, "frações parciais é o caminho direto"},
		{"A integral de x ln x dx pede a substituição u = x^2", false, "isso deixa o ln x de fora"},
		{"A integral de sin^3 x cos^2 x dx pede frações parciais", false, "o integrando é trigonométrico, não racional"},
	})
}

func seriesOperationsProblem() generator.Problem {
	return countCalcVerdicts("Quantas dessas afirmações sobre operações com séries são verdadeiras?", []calcVerdict{
		{"Se sum a_n e sum b_n convergem, então sum (a_n+b_n) converge", true, "o limite de uma soma é a soma dos limites"},
		{"Se sum a_n converge, então sum c a_n converge para uma constante c", true, "a multiplicação por escalar multiplica a soma por c"},
		{"Se sum a_n diverge e c é não nulo, então sum c a_n diverge", true, "a multiplicação por escalar não pode corrigir a divergência"},
		{"Alterar um número finito de termos não afeta a convergência", true, "a cauda decide a convergência"},
		{"Convergência absoluta implica convergência", true, "o critério de Cauchy se aplica à série dos valores absolutos"},
		{"A soma de duas séries divergentes pode convergir", true, "sum 1/n e sum -1/n dão a série nula"},
		{"A adição termo a termo é válida para séries convergentes", true, "esta é a linearidade de somas convergentes"},
		{"Multiplicar uma série convergente por zero resulta na série nula", true, "todo termo se torna zero"},
		{"Se ambas as séries divergem, então sua soma diverge", false, "uma série e sua negativa divergem, mas somam zero"},
		{"Se soma a_n converge, então soma |a_n| converge", false, "a série harmônica alternada é um contraexemplo"},
		{"Reordenar uma série condicionalmente convergente preserva sua soma", false, "o teorema de Riemann permite qualquer soma"},
		{"Se a_n tende a zero, então soma a_n converge", false, "a série harmônica tem termos tendendo a zero e diverge"},
		{"Se soma a_n e soma b_n convergem, então soma a_n b_n converge", false, "produtos termo a termo não precisam convergir"},
		{"A soma de uma série convergente com uma divergente converge", false, "ela diverge"},
		{"A multiplicação termo a termo é válida para séries convergentes", false, "produtos de séries convergentes não são somas termo a termo"},
		{"Se soma a_n converge, então soma (-1)^n a_n converge absolutamente", false, "os sinais não tornam uma série condicionalmente convergente absoluta"},
	})
}

func pSeriesProblem() generator.Problem {
	return countCalcVerdicts("Quantas destas afirmações sobre séries-p são verdadeiras?", []calcVerdict{
		{"soma 1/n^2 converge", true, "p = 2 é maior que 1"},
		{"soma 1/n^(3/2) converge", true, "p = 3/2 é maior que 1"},
		{"soma 1/n diverge", true, "p = 1 está na fronteira"},
		{"soma 1/sqrt(n) diverge", true, "p = 1/2 é no máximo 1"},
		{"soma 1/n^p converge exatamente quando p > 1", true, "este é o teste da série-p"},
		{"soma 1/n^(1/2) diverge", true, "o expoente é 1/2"},
		{"soma 1/n^4 converge", true, "p = 4 é maior que 1"},
		{"soma 1/n^(1.1) converge", true, "p = 1,1 é maior que 1"},
		{"a soma de 1/n^(0,9) converge", false, "o expoente é menor que 1"},
		{"a soma de 1/n^2 diverge", false, "p = 2 dá convergência"},
		{"Uma p-série converge para todo p pelo menos 1", false, "ela diverge em p = 1"},
		{"a soma de 1/n^(2/3) converge", false, "o expoente é menor que 1"},
		{"a soma de 1/n^3 diverge", false, "p = 3 dá convergência"},
		{"Uma p-série converge para todo p > 0", false, "ela diverge para 0 < p <= 1"},
		{"a soma de 1/n^(1,5) diverge", false, "p = 1,5 dá convergência"},
		{"a soma de 1/n^(0,1) converge", false, "o expoente é menor que 1"},
	})
}

func dirichletTestProblem() generator.Problem {
	return countCalcVerdicts("Quantas dessas afirmações sobre o teste de Dirichlet são verdadeiras?", []calcVerdict{
		{"Dirichlet: somas parciais limitadas de a_n e b_n decrescendo para 0 dão a convergência de soma a_n b_n", true, "este é o teste"},
		{"Abel: soma a_n converge e b_n monótona e limitada dá a convergência de soma a_n b_n", true, "este é o teste de Abel"},
		{"a soma de sin(n)/n converge por Dirichlet", true, "as somas parciais de sin n são limitadas e 1/n decresce para zero"},
		{"a soma de (-1)^n/sqrt(n) converge por Dirichlet", true, "os sinais alternados têm somas parciais limitadas"},
		{"Dirichlet precisa de somas parciais limitadas, não da convergência de soma a_n", true, "a limitação é a hipótese mais fraca"},
		{"a soma de cos(n)/n converge por Dirichlet", true, "as somas parciais de cos n são limitadas"},
		{"O teste das séries alternadas é um caso especial de Dirichlet", true, "tome a_n = (-1)^n"},
		{"a soma de sin(n)/n^2 converge absolutamente", true, "a série dos valores absolutos é limitada por 1/n^2"},
		{"Dirichlet precisa que soma a_n convirja", false, "somas parciais limitadas bastam"},
		{"Dirichlet exige que a_n decresça", false, "a hipótese de monotonicidade é sobre b_n"},
		{"a soma de sin(n) converge pelo critério de Dirichlet", false, "b_n = 1 não tende a zero"},
		{"Dirichlet prova convergência absoluta", false, "em geral, prova convergência condicional"},
		{"o teste de Abel exige que b_n decresça até zero", false, "exige monotonicidade e limitação"},
		{"a soma de cos(n)/sqrt(n) converge absolutamente", false, "a série dos módulos se comporta como 1/sqrt(n)"},
		{"Dirichlet se aplica apenas a séries alternadas", false, "séries de senos e cossenos também se qualificam"},
		{"a soma de sin(n)/n diverge", false, "Dirichlet garante convergência"},
	})
}

func lagrangeStatementsProblem() generator.Problem {
	return countCalcVerdicts("Quantas destas afirmações sobre multiplicadores de Lagrange são verdadeiras?", []calcVerdict{
		{"O máximo de x+y em x^2+y^2=r^2 é r sqrt(2)", true, "o ponto da diagonal dá r sqrt(2)"},
		{"O mínimo de x^2+y^2 dado x+y=s é s^2/2", true, "o ponto simétrico é o mais próximo da origem"},
		{"O máximo de xy dado x+y=s é s^2/4", true, "o ponto simétrico dá s^2/4"},
		{"A condição de Lagrange é grad f = lambda grad g", true, "os gradientes são paralelos"},
		{"O gradiente da restrição deve ser não nulo para o multiplicador existir", true, "caso contrário, a condição nada diz"},
		{"Os extremos ocorrem onde os gradientes são paralelos ou a restrição é singular", true, "esses são os dois casos do teorema"},
		{"O máximo de x+y em x^2+y^2=1 é sqrt(2)", true, "substitua r = 1"},
		{"O mínimo de x^2+y^2 em x+y=2 é 2", true, "o ponto (1,1) dá 2"},
		{"O máximo de x+y em x^2+y^2=1 é 1", false, "o ponto da diagonal dá sqrt(2)"},
		{"A condição de Lagrange é grad f = 0", false, "isso é teoria de ponto crítico sem restrição"},
		{"O máximo de xy dado x+y=4 é 8", false, "o máximo é 4"},
		{"O multiplicador sempre é igual ao valor máximo", false, "ele mede a sensibilidade, não o valor"},
		{"O gradiente da restrição pode ser zero sem tratamento especial", false, "o teorema precisa de uma restrição regular"},
		{"O máximo de x+y em um círculo de raio 2 é 2", false, "é 2 sqrt(2)"},
		{"Os multiplicadores de Lagrange se aplicam apenas a restrições lineares", false, "restrições suaves são permitidas"},
		{"O mínimo de x^2+y^2 em x+y=2 é 4", false, "o mínimo é 2"},
	})
}

func iteratedLimitsProblem() generator.Problem {
	return countCalcVerdicts("Quantas dessas afirmações sobre limites iterados são verdadeiras?", []calcVerdict{
		{"Se o limite duplo e um limite iterado existem, eles são iguais", true, "o limite iterado é uma restrição do limite duplo"},
		{"Os limites iterados podem diferir quando o limite duplo não existe", true, "caminhos diferentes podem dar valores diferentes"},
		{"x^2 y^2/(x^2+y^2) tem limites iterados 0 e limite duplo 0", true, "a limitação por y^2 dá o limite duplo"},
		{"A convergência uniforme em uma variável justifica a troca dos limites", true, "a uniformidade torna a troca válida"},
		{"xy/(x^2+y^2) tem limites iterados 0, mas nenhum limite duplo na origem", true, "o caminho diagonal dá 1/2"},
		{"Uma função contínua em um retângulo compacto permite trocar os limites", true, "a continuidade em um conjunto compacto é suficiente"},
		{"Os limites iterados ao longo dos eixos podem diferir do limite ao longo de y = x", true, "a dependência do caminho expõe a diferença"},
		{"Um limite duplo implica ambos os limites iterados quando eles existem", true, "restrinja o limite duplo a cada eixo"},
		{"Os limites iterados sempre são iguais entre si", false, "a função xy/(x^2+y^2) os separa"},
		{"Limites iterados iguais implicam que o limite duplo existe", false, "os limites por caminhos ainda podem discordar"},
		{"xy/(x^2+y^2) tem limite duplo 0 na origem", false, "o caminho diagonal dá 1/2"},
		{"Os limites sempre podem ser trocados", false, "é necessária uniformidade ou compacidade"},
		{"A existência do limite duplo exige limites iterados iguais", false, "os limites iterados podem não existir"},
		{"(x-y)/(x+y) tem limites iterados iguais na origem", false, "os dois limites ao longo dos eixos são 1 e -1"},
		{"Limites iterados existem apenas para funções contínuas", false, "muitas funções descontínuas os possuem"},
		{"Um limite ao longo de um caminho é o mesmo que um limite duplo", false, "um caminho não pode controlar todos os caminhos"},
	})
}

func vectorIdentitiesProblem() generator.Problem {
	return countCalcVerdicts("Quantas destas identidades vetoriais são verdadeiras?", []calcVerdict{
		{"rot grad f = 0", true, "as derivadas parciais mistas comutam"},
		{"div rot F = 0", true, "o divergente de um rotacional se anula"},
		{"div(fF) = f div F + grad f escalar F", true, "esta é a regra do produto para o divergente"},
		{"rot(fF) = f rot F + grad f vetorial F", true, "esta é a regra do produto para o rotacional"},
		{"div(F vetorial G) = G escalar rot F - F escalar rot G", true, "este é o divergente de um produto vetorial"},
		{"O rotacional do gradiente de qualquer campo escalar suave se anula", true, "a identidade é universal"},
		{"O divergente do rotacional de qualquer campo vetorial suave se anula", true, "a identidade é universal"},
		{"grad(div F) não é geralmente igual ao laplaciano de F", true, "o termo que falta é rot rot F"},
		{"div rot F = div F", false, "o lado esquerdo é sempre zero"},
		{"rot grad f = grad f", false, "o lado esquerdo é sempre zero"},
		{"div(fF) = f div F", false, "o termo do gradiente está faltando"},
		{"rot(F vetorial G) = F div G - G div F", false, "a identidade correta tem mais termos"},
		{"grad div F = laplaciano F sempre", false, "o termo rot rot não precisa se anular"},
		{"div(F vetorial G) = F escalar rot G - G escalar rot F", false, "os sinais estão invertidos"},
		{"rot rot F = 0 sempre", false, "isso só se anula para campos irrotacionais"},
		{"grad(fg) = grad f grad g", false, "a regra do produto dá f grad g + g grad f"},
	})
}
